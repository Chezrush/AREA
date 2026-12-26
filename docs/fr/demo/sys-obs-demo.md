> **Traduction** de [`sys-obs-demo.md`](../../en/demo/sys-obs-demo.md). En cas d'écart, la version anglaise fait foi.

# Démo SYS-OBS : d'un clone neuf aux tableaux de bord

Ce parcours ne demande **aucun compte tiers** : les événements sont poussés à `engine` à la main, et les
exécutions échouent à la réaction Discord faute de compte connecté. Cet échec est attendu : il remplit les
vues d'échecs. Les critères montrés sont listés dans [SYS-OBS](../features/sys-obs.md).

Prérequis : Docker avec Compose v2.24 ou plus récent, et `curl`.

## 1. Configurer

```sh
git clone https://github.com/Chezrush/AREA
cd AREA
cp .env.example .env
```

Dans `.env`, régler :

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=http://alloy:4318
```

Les autres variables d'observabilité de `.env.example` ont déjà des valeurs de développement :
`GRAFANA_PORT`, `GRAFANA_ADMIN_PASSWORD`, `GRAFANA_DB_PASSWORD`, `METRICS_DB_PASSWORD`,
`ENGINE_METRICS_PORT` et `GLITCHTIP_SECRET_KEY`.

**Avec OrbStack**, régler aussi `CADVISOR_CONTAINERD_SOCKET=/var/run/docker/containerd/containerd.sock`,
pour que les panneaux des conteneurs puissent les nommer.

## 2. Démarrer

```sh
docker compose --profile observability up --build -d
docker compose --profile observability ps
```

Attendre que les services soient « healthy ».

## 3. Créer un compte

1. Ouvrir <http://localhost:8080/register> et s'inscrire.
2. Ouvrir le message dans Mailpit (<http://localhost:8025>), suivre le lien et confirmer avec le mot de passe.
3. Se connecter.

## 4. Créer un workflow

Ouvrir <http://localhost:8080/workflows/new> :

| Étape | À choisir | Champs |
|---|---|---|
| Nom du workflow | | `Demo SYS-OBS` |
| Déclencheur | GitHub : Une issue est ouverte dans un dépôt | Dépôt : n'importe quel `propriétaire/nom` |
| Réaction 1 | Discord : Envoyer un message dans le salon connecté | Message : `{{ trigger.title }}` |

Enregistrer. Aucune connexion à un service n'est requise, et son hook existe aussitôt.

## 5. Pousser des événements

Récupérer l'identifiant du hook (colonne `id`) :

```sh
docker compose exec postgres psql -U area -d area -c "SELECT id, workflow_id, provider_id, enabled FROM engine.hooks;"
```

Envoyer des événements à `engine`, avec l'identifiant à la place de `HOOK_ID` :

```sh
docker run --rm --network area_services -v "$PWD/server/proto":/p:ro fullstorydev/grpcurl:latest \
  -plaintext -import-path /p -proto area/engine/v1/engine.proto \
  -d '{"hook_id":"HOOK_ID","events":[
        {"external_id":"1","occurred_at":"2026-12-24T10:00:00Z","outputs":{"title":"First"}},
        {"external_id":"2","occurred_at":"2026-12-24T10:01:00Z","outputs":{"title":"Second"}}]}' \
  engine-api:50051 area.engine.v1.EngineService/RecordEvents
```

La réponse donne un `runId` par nouvel événement. Renvoyer un `external_id` ne crée rien
(`EVENT_STATUS_DUPLICATE`). Les exécutions d'un même appel partagent une trace. Chacune échoue avec le code
`connection.not_found`.

## 6. Regarder le client web

- <http://localhost:8080/activity> : les exécutions de la période, le taux d'échec, et `Demo SYS-OBS` parmi
  les workflows qui échouent le plus.
- Son lien ouvre l'historique ; ouvrir une exécution montre le déclencheur réussi et la réaction échouée.

## 7. Lire l'enregistrement d'une exécution

L'API donne les entrées et les sorties que l'écran d'historique ne montre pas :

```sh
curl -s http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"YOUR_EMAIL","password":"YOUR_PASSWORD","session":"bearer"}'
curl -s http://localhost:8080/api/v1/runs/RUN_ID -H 'Authorization: Bearer TOKEN'
curl -s 'http://localhost:8080/api/v1/stats' -H 'Authorization: Bearer TOKEN'
```

Pour montrer qu'une exécution terminée ne peut pas être réécrite, utiliser les commandes `psql` du
[critère 2](../features/sys-obs.md#2-une-exécution-terminée-nest-jamais-réécrite).

## 8. Métriques

```sh
curl -s http://localhost:9464/metrics | grep area_
```

`area_runs_total{status="failed"}` compte les exécutions de l'étape 5, après 10 s au plus.

## 9. Grafana

Ouvrir <http://localhost:3000>, utilisateur `admin`, mot de passe : la valeur de `GRAFANA_ADMIN_PASSWORD`.
Il est appliqué à la création du volume de Grafana.

1. **AREA - Overview** (page d'accueil) : tous les services en marche, les exécutions des dernières 24 heures
   et où regarder.
2. **AREA - Platform** : trafic de la passerelle et gRPC, file de tâches, conteneurs, PostgreSQL, Redis.
3. **AREA - Product** : utilisateurs, workflows, taux de réussite, exécutions par jour, le workflow en échec
   (désigné par la fin de son identifiant), exécutions par fournisseur.
4. **AREA - Runs** : les exécutions échouées, filtrables par statut ou code d'erreur. Cliquer un `trace_id` et
   choisir « Trace of this run » (Tempo). Cliquer un `run_id` et choisir « Logs of this run » (Loki), où
   apparaît la ligne `run finished`.

## Avec des exécutions réussies (vrais comptes)

**Ce parcours n'a pas été lancé au moment d'écrire cette page.** Créer les applications OAuth de
[GitHub](../providers/github.md) et [Discord](../providers/discord.md) et connecter les deux services, comme
dans la [démo du MVP](mvp-demo.md). Pointer le déclencheur sur un dépôt public à vous, attendre la première
relève (elle ne fait qu'enregistrer les issues existantes), puis ouvrir une issue. L'exécution devrait
réussir et alimenter le taux de réussite et les panneaux de durée.

## Arrêter

```sh
docker compose --profile observability down        # ajouter -v pour effacer aussi les données
```
