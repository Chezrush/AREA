> **Traduction** de [`sys-obs.md`](../../en/features/sys-obs.md). En cas d'écart, la version anglaise fait foi.

# SYS-OBS : des exécutions observables

Où observer chacun des six critères de SYS-OBS. La [démo](../demo/sys-obs-demo.md) lance la pile et produit
les exécutions que lisent les commandes ci-dessous. Elles se lancent à la racine du dépôt.

## 1. Chaque exécution écrit un enregistrement persistant

`engine` garde dans PostgreSQL une ligne par exécution et une par nœud exécuté :

| Demandé | Où c'est enregistré |
|---|---|
| AREA | `runs.workflow_id`, `runs.workflow_version_id` (la version exacte exécutée) |
| Utilisateur | `runs.user_id` |
| Horodatage | `created_at`, `started_at`, `finished_at` de l'exécution et de chaque étape |
| Nœuds, entrées, sorties | `run_steps` : `node_id`, `status`, `attempt`, `inputs` (paramètres après substitution), `outputs`, `error_code` ; les sorties du déclencheur sont dans `runs.trigger_outputs` |
| Résultat | `runs.status`, `runs.error_code` |

Chaque exécution garde aussi le fournisseur de son déclencheur, chaque étape de réaction celui de sa
réaction, et l'exécution son `trace_id`.

Pour le voir :

- **Web** : « Mes workflows » → « Historique » à côté d'un workflow, puis ouvrir une exécution : chaque
  nœud, son statut, ses tentatives et son erreur. Cet écran ne montre ni les entrées ni les sorties.
- **API** : `GET /api/v1/runs/{runId}` renvoie les étapes avec leurs `inputs` et `outputs`
  ([démo, étape 7](../demo/sys-obs-demo.md#7-lire-lenregistrement-dune-exécution)), les `triggerOutputs`, chaque
  essai d'une étape réessayée (`attemptLog`), la réponse du service à une étape échouée (`errorDetail` :
  statut, code et attente, jamais son texte) et les nœuds non atteints avec la raison (`skippedSteps`).
- **Base de données**, utilisateur compris :

  ```sh
  docker compose exec postgres psql -U area -d area -c \
    "SELECT r.id, r.workflow_id, r.user_id, r.created_at, r.finished_at, r.status, s.node_id, s.status, s.inputs, s.outputs
     FROM engine.runs r JOIN engine.run_steps s ON s.run_id = r.id ORDER BY r.created_at DESC, s.created_at LIMIT 10;"
  ```

## 2. Une exécution terminée n'est jamais réécrite

Une exécution est terminée quand son statut est `succeeded`, `failed`, `rejected` ou `expired`. PostgreSQL
lui-même refuse de la modifier, par ces déclencheurs :

| Déclencheur | Table | Refuse, sur une exécution terminée |
|---|---|---|
| `trg_runs_refuse_finished_change` | `engine.runs` | `UPDATE` et `DELETE` de l'exécution |
| `trg_run_steps_refuse_finished_run` | `engine.run_steps` | `INSERT`, `UPDATE` et `DELETE` d'une étape |
| `trg_reviews_refuse_finished_run` | `engine.reviews` | `INSERT`, `UPDATE` et `DELETE` d'une revue |

Les deux derniers verrouillent l'exécution avant de la lire : ni une étape ni une revue ne peut être écrite
pendant qu'une autre transaction termine son exécution. Ils sont définis dans les migrations
[`20261211181000_engine_init.sql`](../../../server/internal/engine/store/migrations/20261211181000_engine_init.sql),
[`20261222100000_run_record.sql`](../../../server/internal/engine/store/migrations/20261222100000_run_record.sql) et
[`20261230100000_reviews.sql`](../../../server/internal/engine/store/migrations/20261230100000_reviews.sql).
Leurs tests sont `TestFinishedRunIsImmutable`, `TestStepsOfAFinishedRunCannotChange` et
`TestReviewsOfAFinishedRunCannotChange` dans
[`migrations_test.go`](../../../server/internal/engine/store/migrations/migrations_test.go).

Pour le voir, même avec l'administrateur de la base, dès qu'une exécution est terminée :

```sh
docker compose exec postgres psql -U area -d area -c \
  "UPDATE engine.runs SET error_code = 'rewritten' WHERE status = 'failed';"
# ERROR:  run <id> is finished (failed) and cannot change

docker compose exec postgres psql -U area -d area -c \
  "DELETE FROM engine.run_steps WHERE run_id IN (SELECT id FROM engine.runs WHERE status = 'failed');"
# ERROR:  steps of a finished run cannot change
```

## 3. Nombre d'exécutions, taux d'échec et durée par HTTP

`engine-api` sert `GET /metrics` au format texte de Prometheus, sur `127.0.0.1:9464`
(`ENGINE_METRICS_PORT`), avec ou sans le profil `observability` :

```sh
curl http://localhost:9464/metrics
```

| Métrique | Type | Étiquettes |
|---|---|---|
| `area_runs_total` | compteur | `status` : `succeeded`, `failed`, `rejected`, `expired` |
| `area_run_duration_seconds` | histogramme, de la création au statut final | `status` |
| `area_queue_jobs` | jauge, tâches achevées exclues | `kind`, `state` : `available`, `pending`, `running`, `scheduled`, `retry_scheduled`, `retryable`, `cancelled`, `discarded` |
| `area_queue_oldest_available_age_seconds` | jauge | `kind` |

Le taux d'échec, en PromQL (Grafana → Explore → Prometheus) :

```promql
rate(area_runs_total{status="failed"}[5m]) / ignoring(status) sum without(status) (rate(area_runs_total[5m]))
```

Chaque réplique d'`engine-api` sert les mêmes totaux : on les agrège avec `max`, jamais avec `sum`. Les
valeurs sont lues en base à chaque collecte et mises en cache `ENGINE_METRICS_CACHE_TTL` (10 s).

Les mêmes chiffres pour un seul utilisateur, en JSON, sont sur `GET /api/v1/stats`
([contrat](../../../server/api/openapi.yaml)).

## 4. Un tableau de bord provisionné démarre avec la pile

```sh
docker compose --profile observability up --build -d
```

Ouvrir <http://localhost:3000> (utilisateur `admin`, mot de passe `GRAFANA_ADMIN_PASSWORD`). Le dossier
**AREA** contient quatre tableaux de bord, chargés depuis
[`deploy/observability/grafana/`](../../../deploy/observability/grafana/) avec leurs sources de données.
Rien n'est configuré à la main.

| Tableau de bord | Ce qu'il montre |
|---|---|
| AREA - Overview (page d'accueil) | Est-ce que tout va bien : services en marche, erreurs et latence du moment, plus ancienne tâche en attente ; exécutions, taux de réussite et durée de la période ; échecs par code d'erreur, disponibilité des services, connexions à refaire |
| AREA - Platform | État de chaque service, trafic, latence et erreurs HTTP et gRPC, file de tâches, conteneurs, PostgreSQL, Redis, Traefik |
| AREA - Product | Utilisateurs et croissance, activation, exécutions, taux de réussite et durées par jour, ce qui échoue (workflows, fournisseurs, codes d'erreur), connexions à refaire |
| AREA - Runs | Filtres par statut, code d'erreur et fournisseur du déclencheur ; totaux, tendances et liste des exécutions, chacune avec un lien vers sa trace (`trace_id`) et ses journaux (`run_id`) |

Les panneaux d'exécutions sont vides tant qu'aucune n'existe. Le panneau des durées du tableau Product ne
compte que les exécutions réussies, et les débits demandent quelques minutes de trafic.

## 5. Depuis le seul client web : combien d'exécutions, et quel AREA échoue le plus

Se connecter et ouvrir **Activité** (`/activity`). Choisir « Aujourd'hui », « 7 derniers jours » ou
« 30 derniers jours ». La page montre le nombre d'exécutions, le taux d'échec, la plus longue, les totaux
par statut, **les workflows qui échouent le plus** (dix au plus, chacun lié à son historique) et les
exécutions par jour. Les jours sont en UTC. Seules les exécutions de l'utilisateur connecté sont comptées.

## 6. L'historique, les métriques et les vues web lisent un seul stockage

Il n'y a qu'un enregistrement d'une exécution : les tables `engine.runs` et `engine.run_steps`.

| Lecteur | Comment il les lit |
|---|---|
| Historique (web, mobile, API) | `ListRuns`, `CountRuns` et `GetRun`, sur les tables |
| `/activity` et `GET /v1/stats` | `GetRunStats`, sur les tables |
| `/metrics` | vues `stats_run_totals` et `stats_run_duration_buckets` |
| Grafana, tableaux Overview, Product et Runs | vues `engine.stats_*`, par le rôle `grafana`, qui lit des vues et aucune table |

Aucun compteur n'est tenu à part : un redémarrage ne perd rien et deux lecteurs ne peuvent pas diverger,
hormis le cache de 10 s de `/metrics` et le délai de rafraîchissement de chaque écran. Prometheus garde sa
propre copie de ce qu'il a collecté (15 jours) : c'est un échantillon de cet enregistrement, pas une
seconde source. Le tableau Platform, les journaux (Loki) et les traces (Tempo) décrivent les services, pas
l'enregistrement des exécutions.

## Limites connues

- Le profil `observability` est fait pour une machine de développement : `compose.prod.yaml` ne le lance
  pas. Alloy monte la socket Docker, qui donne le contrôle de l'hôte, et cAdvisor monte des répertoires de
  l'hôte (en lecture seule).
- `/metrics` n'a pas d'authentification ; en développement il est lié à `127.0.0.1`.
- Les compteurs sont calculés depuis la base : purger des exécutions les ferait baisser, ce que Prometheus
  lit comme une remise à zéro. Rien ne purge d'exécution aujourd'hui.
- Les déclencheurs protègent contre le code applicatif, pas contre le rôle propriétaire des tables, qui
  peut les supprimer ([ADR 0026](../adr/0026-persistence-as-built.md)).
- `rejected` et `expired` ne sont pas encore produits : ils relèvent de la revue humaine, non construite.
- Une exécution non terminée compte dans le total, pas dans le taux d'échec.
- Les exécutions enregistrées avant ces colonnes n'ont ni `trace_id` ni fournisseur.
- « Utilisateurs actifs sur 7 jours » compte les comptes qui se sont connectés ou dont une session a
  servi. Une session fermée ne compte que par sa connexion.
- Une connexion à un service n'apparaît en `needs_reauth` qu'une fois qu'un usage de son jeton la trouve
  perdue.
- Aucune alerte n'est configurée. Les clients web et mobile n'envoient pas de traces.
- Prometheus garde 15 jours, Loki et Tempo 7 jours.
