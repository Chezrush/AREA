-- Modèle de persistance proposé pour AREA (spike, PostgreSQL 18).
-- Principe : tables relationnelles pour tout ce qui porte une règle d'intégrité
-- (identités, structure des workflows, déduplication, exécutions) ; JSONB uniquement pour
-- les données propres à un type de nœud (configuration, sorties), dont le schéma est
-- déclaré par le catalogue côté Go et validé à l'enregistrement.

BEGIN;

-- ---------------------------------------------------------------- rôles
-- area_owner (propriétaire, migrations) crée les objets ; le serveur se connecte avec
-- area_app, qui n'a que le DML nécessaire (moindre privilège).
DO $$ BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'area_app') THEN
    CREATE ROLE area_app LOGIN PASSWORD 'spike-only-not-a-secret';
  END IF;
END $$;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO area_app;

-- ---------------------------------------------------------------- comptes
CREATE TABLE users (
  id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  email          text NOT NULL,
  password_hash  text,                     -- argon2id/bcrypt ; NULL si compte OIDC seul
  email_verified_at timestamptz,
  locale         text NOT NULL DEFAULT 'fr',
  created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_uq ON users (lower(email));

-- Identité externe OIDC liée à un compte local : « qui est l'utilisateur ».
CREATE TABLE user_identities (
  id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  issuer     text NOT NULL,                -- claim iss
  subject    text NOT NULL,                -- claim sub (jamais l'email, qui peut changer)
  linked_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (issuer, subject)
);

-- ---------------------------------------------------------------- services et jetons
-- Accès délégué OAuth2 : « ce que le produit peut faire chez un Service ».
-- Les jetons sont chiffrés par le serveur Go (enveloppe AES-256-GCM) avant l'INSERT :
-- la base ne voit jamais le clair ni la clé maîtresse (KEK).
CREATE TABLE service_connections (
  id                  bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id             bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  service_key         text NOT NULL,       -- clé du catalogue (ex. 'github')
  external_account_id text NOT NULL,       -- compte chez le Service
  scopes              text[] NOT NULL DEFAULT '{}',
  key_id              text NOT NULL,       -- version de KEK utilisée (rotation)
  dek_wrapped         bytea NOT NULL,      -- clé de données chiffrée par la KEK
  access_token_enc    bytea NOT NULL,      -- nonce || chiffré || tag
  refresh_token_enc   bytea,
  access_expires_at   timestamptz,
  status              text NOT NULL DEFAULT 'active'
                      CHECK (status IN ('active', 'needs_reauth', 'revoked')),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, service_key, external_account_id)
);

-- ---------------------------------------------------------------- workflows
CREATE TABLE workflows (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id     bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name        text NOT NULL,
  enabled     boolean NOT NULL DEFAULT false,
  version     integer NOT NULL DEFAULT 1,  -- incrémentée à chaque enregistrement
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- Un nœud = une ligne. La structure (arbre enraciné sur le déclencheur) est contrainte
-- par la base ; la configuration propre au type est en JSONB.
CREATE TABLE workflow_nodes (
  id              bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  workflow_id     bigint NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
  ref             text NOT NULL,           -- 'trigger', 'node_2'… : nom utilisé dans {{ }}
  kind            text NOT NULL CHECK (kind IN ('trigger', 'condition', 'reaction')),
  type_key        text NOT NULL,           -- composant du catalogue (ex. 'gmail.new_mail')
  config          jsonb NOT NULL DEFAULT '{}',
  parent_node_id  bigint,
  parent_kind     text,                    -- copie du kind du parent, garantie par la FK
  branch          text CHECK (branch IN ('true', 'false')),
  UNIQUE (workflow_id, ref),
  UNIQUE (workflow_id, id, kind),          -- cible de la FK composite ci-dessous
  -- le parent appartient au même workflow, et parent_kind est bien son kind
  FOREIGN KEY (workflow_id, parent_node_id, parent_kind)
    REFERENCES workflow_nodes (workflow_id, id, kind) ON DELETE CASCADE,
  -- seul le déclencheur est sans parent
  CHECK ((kind = 'trigger') = (parent_node_id IS NULL)),
  CHECK ((parent_node_id IS NULL) = (parent_kind IS NULL)),
  -- une branche true/false n'existe que sous la condition
  CHECK ((parent_kind = 'condition') = (branch IS NOT NULL))
);
-- exactement un déclencheur au plus par workflow
CREATE UNIQUE INDEX one_trigger_per_workflow
  ON workflow_nodes (workflow_id) WHERE kind = 'trigger';
-- AU PLUS UNE condition par workflow (règle du sujet, exprimée en contrainte)
CREATE UNIQUE INDEX one_condition_per_workflow
  ON workflow_nodes (workflow_id) WHERE kind = 'condition';
-- chaîne linéaire : un seul successeur par (parent, branche) ; la condition en a donc
-- au plus deux (true / false). Pas de maximum sur le nombre de réactions.
CREATE UNIQUE INDEX one_successor_per_branch
  ON workflow_nodes (parent_node_id, branch) NULLS NOT DISTINCT
  WHERE parent_node_id IS NOT NULL;

-- ---------------------------------------------------------------- hooks
-- État d'un hook (un par déclencheur de workflow actif) : curseur et planification.
CREATE TABLE hooks (
  id                    bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  workflow_id           bigint NOT NULL UNIQUE REFERENCES workflows(id) ON DELETE CASCADE,
  service_connection_id bigint REFERENCES service_connections(id) ON DELETE SET NULL,
  mode                  text NOT NULL CHECK (mode IN ('poll', 'webhook')),
  cursor                jsonb,             -- ex. {"since": "...", "etag": "..."}
  next_poll_at          timestamptz NOT NULL DEFAULT now(),
  locked_until          timestamptz,       -- bail d'un worker (avec FOR UPDATE SKIP LOCKED)
  consecutive_failures  integer NOT NULL DEFAULT 0
);
CREATE INDEX hooks_due ON hooks (next_poll_at);

-- Chaque occurrence vue par un hook. La clé (hook_id, external_event_id) rend
-- l'ingestion idempotente : un même événement ne peut exister qu'une fois.
CREATE TABLE hook_events (
  id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  hook_id           bigint NOT NULL REFERENCES hooks(id) ON DELETE CASCADE,
  external_event_id text NOT NULL,         -- id fourni par le Service, sinon hash stable
  payload           jsonb NOT NULL,        -- clés publiées par le déclencheur
  received_at       timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT hook_events_dedup UNIQUE (hook_id, external_event_id)
);

-- ---------------------------------------------------------------- exécutions
CREATE TABLE workflow_runs (
  id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  workflow_id       bigint NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
  workflow_version  integer NOT NULL,
  hook_event_id     bigint NOT NULL UNIQUE REFERENCES hook_events(id), -- 1 événement = 1 run
  status            text NOT NULL DEFAULT 'pending'
                    CHECK (status IN ('pending', 'running', 'succeeded', 'failed', 'partial')),
  created_at        timestamptz NOT NULL DEFAULT now(),
  finished_at       timestamptz
);

CREATE TABLE run_steps (
  id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  run_id       bigint NOT NULL REFERENCES workflow_runs(id) ON DELETE CASCADE,
  node_ref     text NOT NULL,
  attempt      integer NOT NULL DEFAULT 1,
  status       text NOT NULL CHECK (status IN ('running', 'succeeded', 'failed', 'skipped')),
  output       jsonb,                      -- clés publiées par le nœud, pour les suivants
  error        text,                       -- message nettoyé, jamais de jeton
  started_at   timestamptz NOT NULL DEFAULT now(),
  finished_at  timestamptz,
  UNIQUE (run_id, node_ref, attempt)
);

-- ---------------------------------------------------------------- audit
CREATE TABLE audit_log (
  id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  at          timestamptz NOT NULL DEFAULT now(),
  actor_user_id bigint REFERENCES users(id) ON DELETE SET NULL,
  action      text NOT NULL,               -- 'login', 'service.connect', 'workflow.save'…
  target      text,
  details     jsonb NOT NULL DEFAULT '{}'
);

-- ---------------------------------------------------------------- droits
GRANT SELECT, INSERT, UPDATE, DELETE ON
  users, user_identities, service_connections, workflows, workflow_nodes,
  hooks, hook_events, workflow_runs, run_steps TO area_app;
-- journal en ajout seul : le serveur ne peut ni modifier ni effacer l'audit
GRANT SELECT, INSERT ON audit_log TO area_app;

-- Row-Level Security (défense en profondeur, à valider) : le serveur positionne
-- app.user_id par transaction ; une requête oubliant le filtre user_id ne voit rien.
ALTER TABLE workflows ENABLE ROW LEVEL SECURITY;
CREATE POLICY workflows_owner ON workflows TO area_app
  USING (user_id = current_setting('app.user_id', true)::bigint
         OR current_setting('app.role', true) = 'engine');

COMMIT;
