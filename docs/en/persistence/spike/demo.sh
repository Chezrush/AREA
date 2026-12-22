#!/usr/bin/env bash
# Spike persistance AREA : démonstration reproductible.
#   ./demo.sh            PostgreSQL seul (démos a → e + mesures)
#   ./demo.sh --compare  ajoute MySQL et MongoDB (mesures + dédup MongoDB)
# Prérequis : Docker (Compose v2), openssl, python3. Tout est supprimé à la fin.
set -euo pipefail
cd "$(dirname "$0")"

P=area-persist-spike
DC=(docker compose -p "$P" -f docker-compose.yml)
COMPARE=0; [[ "${1:-}" == "--compare" ]] && COMPARE=1
trap '"${DC[@]}" --profile compare down -v >/dev/null 2>&1 || true' EXIT

now() { python3 -c 'import time; print(time.time())'; }
title() { printf '\n=== %s ===\n' "$*"; }
owner() { "${DC[@]}" exec -T postgres psql -U area_owner -d area -v ON_ERROR_STOP=1 -q "$@"; }
app()   { "${DC[@]}" exec -T postgres psql -U area_app   -d area -v ON_ERROR_STOP=1 -q "$@"; }

wait_healthy() { # $1 = service ; affiche le temps jusqu'à « healthy »
  local t0 t1 cid; t0=$(now)
  "${DC[@]}" --profile compare up -d "$1" >/dev/null 2>&1
  cid=$("${DC[@]}" --profile compare ps -q "$1")
  until [[ "$(docker inspect -f '{{.State.Health.Status}}' "$cid")" == healthy ]]; do sleep 0.2; done
  t1=$(now); printf '%-9s prêt (healthy) en %.1f s\n' "$1" "$(echo "$t1 - $t0" | bc -l)"
}

title "Démarrage (image déjà téléchargée)"
SERVICES=(postgres); [[ $COMPARE == 1 ]] && SERVICES+=(mysql mongo)
for s in "${SERVICES[@]}"; do wait_healthy "$s"; done
docker exec "$("${DC[@]}" ps -q postgres)" postgres --version
sleep 10
title "Mémoire au repos (docker stats, 10 s après healthy, base vide)"
docker stats --no-stream --format 'table {{.Name}}\t{{.MemUsage}}' \
  $("${DC[@]}" --profile compare ps -q)

title "(a) Création du schéma (rôle propriétaire)"
owner -f - < schema.sql
owner -c '\dt'

title "(b) Workflow : 1 déclencheur, 5 réactions, 1 condition (4 réactions sur la branche vraie)"
owner <<'SQL'
INSERT INTO users (email, password_hash) VALUES ('alice@example.test', '$argon2id$demo');
INSERT INTO workflows (user_id, name, enabled) VALUES (1, 'Issue critique -> alerte', true);
-- déclencheur → node_2 → node_3 → node_4 (condition) → vrai : node_5 → node_6 ; faux : node_7
INSERT INTO workflow_nodes (workflow_id, ref, kind, type_key, config) VALUES
  (1, 'trigger', 'trigger', 'github.issue_opened', '{"repo": "demo/area"}');
INSERT INTO workflow_nodes (workflow_id, ref, kind, type_key, config, parent_node_id, parent_kind, branch) VALUES
  (1, 'node_2', 'reaction',  'drive.create_file',  '{"name": "{{ trigger.title }}"}', 1, 'trigger',  NULL),
  (1, 'node_3', 'reaction',  'sheets.append_row',  '{"cells": ["{{ node_2.file_id }}"]}', 2, 'reaction', NULL),
  (1, 'node_4', 'condition', 'core.contains',      '{"left": "{{ trigger.labels }}", "right": "critical"}', 3, 'reaction', NULL),
  (1, 'node_5', 'reaction',  'discord.send',       '{"text": "Critique : {{ trigger.title }}"}', 4, 'condition', 'true'),
  (1, 'node_6', 'reaction',  'gmail.send',         '{"to": "oncall@example.test"}', 5, 'reaction', NULL),
  (1, 'node_7', 'reaction',  'todoist.add_task',   '{"content": "{{ trigger.title }}"}', 4, 'condition', 'false');
SQL
owner <<'SQL'
WITH RECURSIVE t AS (
  SELECT id, ref, kind, type_key, branch, 0 AS depth, ref::text AS path
  FROM workflow_nodes WHERE workflow_id = 1 AND parent_node_id IS NULL
  UNION ALL
  SELECT n.id, n.ref, n.kind, n.type_key, n.branch, t.depth + 1, t.path || '>' || n.ref
  FROM workflow_nodes n JOIN t ON n.parent_node_id = t.id)
SELECT repeat('  ', depth) || ref AS noeud, kind, type_key, coalesce(branch, '') AS branche
FROM t ORDER BY path;
SQL

title "(d) Règles structurelles refusées PAR LA BASE"
echo "-- deuxième condition dans le même workflow :"
owner -c "INSERT INTO workflow_nodes (workflow_id, ref, kind, type_key, parent_node_id, parent_kind)
          VALUES (1, 'node_8', 'condition', 'core.equals', 6, 'reaction');" 2>&1 || true
echo "-- deuxième successeur de node_2 (la chaîne doit rester linéaire) :"
owner -c "INSERT INTO workflow_nodes (workflow_id, ref, kind, type_key, parent_node_id, parent_kind)
          VALUES (1, 'node_9', 'reaction', 'gmail.send', 2, 'reaction');" 2>&1 || true
echo "-- réaction sans parent (seul le déclencheur peut être racine) :"
owner -c "INSERT INTO workflow_nodes (workflow_id, ref, kind, type_key)
          VALUES (1, 'node_10', 'reaction', 'gmail.send');" 2>&1 || true

title "(c) Même événement de hook reçu deux fois → une seule exécution"
owner -c "INSERT INTO hooks (workflow_id, mode) VALUES (1, 'poll');"
# Ingestion telle que le moteur Go la ferait, en une transaction, avec le rôle applicatif :
# événement (idempotent) + run (seulement si l'événement est nouveau) + curseur avancé.
ingest() { # $1 = id externe de l'événement
  app <<SQL
BEGIN;
SET LOCAL app.role = 'engine';
WITH ev AS (
  INSERT INTO hook_events (hook_id, external_event_id, payload)
  VALUES (1, '$1', '{"title": "Prod en panne", "labels": ["critical"]}')
  ON CONFLICT ON CONSTRAINT hook_events_dedup DO NOTHING
  RETURNING id, hook_id),
run AS (
  INSERT INTO workflow_runs (workflow_id, workflow_version, hook_event_id)
  SELECT w.id, w.version, ev.id
  FROM ev JOIN hooks h ON h.id = ev.hook_id JOIN workflows w ON w.id = h.workflow_id
  RETURNING id)
UPDATE hooks SET cursor = jsonb_build_object('last_seen', '$1'),
                 next_poll_at = now() + interval '1 minute'
WHERE id = 1
RETURNING '$1' AS evenement, (SELECT count(*) FROM run) AS runs_crees;
COMMIT;
SQL
}
echo "-- réception 1 puis réception 2 du même événement gh-issue-4242 :"
ingest gh-issue-4242
ingest gh-issue-4242
echo "-- 20 réceptions SIMULTANÉES de gh-issue-4243 (20 connexions en parallèle) :"
for _ in $(seq 20); do ingest gh-issue-4243 >/dev/null & done; wait
owner <<'SQL'
SELECT e.external_event_id, count(r.id) AS runs
FROM hook_events e LEFT JOIN workflow_runs r ON r.hook_event_id = e.id
GROUP BY 1 ORDER BY 1;
SELECT count(*) AS total_hook_events, (SELECT count(*) FROM workflow_runs) AS total_runs FROM hook_events;
SELECT cursor FROM hooks WHERE id = 1;
SQL

title "(e) Jeton OAuth2 chiffré par l'application (enveloppe AES-256-GCM, KEK hors base)"
export AREA_KEK_B64; AREA_KEK_B64=$(openssl rand -base64 32)   # en vrai : secret Docker / KMS
export AREA_AAD="service_connection:1:access_token"
TOKEN="gho_SpikeDemoAccessToken0123456789abcd"
gocrypt() { docker run --rm -e AREA_KEK_B64 -e AREA_AAD -v "$PWD/crypto:/src:ro" -w /src \
              -e GOCACHE=/tmp/gocache golang:1.25-alpine go run main.go "$@"; }
read -r DEK CT < <(gocrypt encrypt "$TOKEN")
owner -c "INSERT INTO service_connections (user_id, service_key, external_account_id, key_id,
            dek_wrapped, access_token_enc, access_expires_at)
          VALUES (1, 'github', '4242', 'kek-v1', '\\x$DEK', '\\x$CT', now() + interval '1 hour');"
owner -c "SELECT service_key, key_id, length(access_token_enc) AS octets,
                 left(encode(access_token_enc, 'hex'), 32) || '…' AS debut_hex,
                 position(convert_to('$TOKEN', 'UTF8') IN access_token_enc) AS clair_trouve
          FROM service_connections;"
echo "-- témoin : une valeur volontairement stockée EN CLAIR"
owner -c "INSERT INTO workflows (user_id, name) VALUES (1, 'TEMOIN-EN-CLAIR-7f3a'); CHECKPOINT;"
PGC=$("${DC[@]}" ps -q postgres)
echo "-- recherche dans les fichiers de données de PostgreSQL (après CHECKPOINT) :"
printf 'témoin en clair  : %s fichier(s)\n' "$(docker exec "$PGC" sh -c 'grep -rl TEMOIN-EN-CLAIR-7f3a /var/lib/postgresql | wc -l')"
printf 'jeton OAuth2     : %s fichier(s)\n' "$(docker exec "$PGC" sh -c "grep -rl $TOKEN /var/lib/postgresql | wc -l")"
echo "-- relecture depuis la base et déchiffrement par l'application (KEK fournie) :"
read -r DEK2 CT2 < <(owner -At -F ' ' -c "SELECT encode(dek_wrapped,'hex'), encode(access_token_enc,'hex') FROM service_connections WHERE id = 1;")
gocrypt decrypt "$DEK2" "$CT2"
echo "-- même chiffré, autre ligne (AAD différente) : refusé"
AREA_AAD="service_connection:2:access_token" gocrypt decrypt "$DEK2" "$CT2" 2>&1 || true

title "Moindre privilège et RLS (rôle area_app)"
app -c "DELETE FROM audit_log;" 2>&1 || true
app -c "DROP TABLE workflows;" 2>&1 || true
app -c "BEGIN; SET LOCAL app.user_id = '999'; SELECT count(*) AS workflows_visibles_user_999 FROM workflows; COMMIT;"
app -c "BEGIN; SET LOCAL app.user_id = '1';   SELECT count(*) AS workflows_visibles_user_1   FROM workflows; COMMIT;"

if [[ $COMPARE == 1 ]]; then
  title "MongoDB : même démonstration de déduplication"
  M=$("${DC[@]}" --profile compare ps -q mongo)
  docker exec "$M" mongod --version | awk "NR==1"
  docker exec "$M" mongosh --quiet --eval '
    try { rs.initiate({_id: "rs0", members: [{_id: 0, host: "localhost:27017"}]}) } catch (e) {}
    while (!db.hello().isWritablePrimary) { sleep(200) }
    const d = db.getSiblingDB("area");
    d.hook_events.createIndex({hook_id: 1, external_event_id: 1}, {unique: true});
    function ingest(id) {
      const s = db.getMongo().startSession();
      try {
        s.startTransaction();
        const sd = s.getDatabase("area");
        const ev = sd.hook_events.insertOne({hook_id: 1, external_event_id: id, payload: {}});
        sd.workflow_runs.insertOne({workflow_id: 1, hook_event_id: ev.insertedId});
        sd.hooks.updateOne({_id: 1}, {$set: {cursor: id}}, {upsert: true});
        s.commitTransaction(); print(id + " : run créé");
      } catch (e) { s.abortTransaction(); print(id + " : refusé (code " + e.code + ")"); }
    }
    ingest("gh-issue-4242"); ingest("gh-issue-4242");
    print("runs = " + d.workflow_runs.countDocuments());'
fi

title "Nettoyage (docker compose down -v)"
"${DC[@]}" --profile compare down -v 2>&1 | tail -1
