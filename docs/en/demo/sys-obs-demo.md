# SYS-OBS demo: from a fresh clone to the dashboards

French translation: [docs/fr/demo/sys-obs-demo.md](../../fr/demo/sys-obs-demo.md). This English file wins if they differ.

This path needs **no third-party account**: events are pushed to `engine` by hand, and the runs fail at the
Discord reaction because no account is connected. That failure is expected: it fills the failure views.
The criteria it shows are listed in [SYS-OBS](../features/sys-obs.md).

Requirements: Docker with Compose v2.24 or later, and `curl`.

## 1. Configure

```sh
git clone https://github.com/Chezrush/AREA
cd AREA
cp .env.example .env
```

In `.env`, set:

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=http://alloy:4318
```

The other observability variables of `.env.example` already hold development values:
`GRAFANA_PORT`, `GRAFANA_ADMIN_PASSWORD`, `GRAFANA_DB_PASSWORD`, `METRICS_DB_PASSWORD`,
`ENGINE_METRICS_PORT` and `GLITCHTIP_SECRET_KEY`.

**With OrbStack**, also set `CADVISOR_CONTAINERD_SOCKET=/var/run/docker/containerd/containerd.sock`,
so that the container panels can name the containers.

## 2. Start

```sh
docker compose --profile observability up --build -d
docker compose --profile observability ps
```

Wait until the services are healthy.

## 3. Create an account

1. Open <http://localhost:8080/register> and register.
2. Open the message in Mailpit (<http://localhost:8025>), follow its link and confirm with the password.
3. Log in.

## 4. Create a workflow

Open <http://localhost:8080/workflows/new>:

| Step | What to choose | Fields |
|---|---|---|
| Workflow name | | `Demo SYS-OBS` |
| Trigger | GitHub: An issue is opened in a repository | Repository: any `owner/name` |
| Reaction 1 | Discord: Send a message to the connected channel | Message: `{{ trigger.title }}` |

Press "Save". No connection is needed to save it, and its hook exists at once.

## 5. Push events

Get the identifier of the hook (column `id`):

```sh
docker compose exec postgres psql -U area -d area -c "SELECT id, workflow_id, provider_id, enabled FROM engine.hooks;"
```

Send events to `engine`, with the identifier in place of `HOOK_ID`:

```sh
docker run --rm --network area_services -v "$PWD/server/proto":/p:ro fullstorydev/grpcurl:latest \
  -plaintext -import-path /p -proto area/engine/v1/engine.proto \
  -d '{"hook_id":"HOOK_ID","events":[
        {"external_id":"1","occurred_at":"2026-12-24T10:00:00Z","outputs":{"title":"First"}},
        {"external_id":"2","occurred_at":"2026-12-24T10:01:00Z","outputs":{"title":"Second"}}]}' \
  engine-api:50051 area.engine.v1.EngineService/RecordEvents
```

The answer gives one `runId` per new event. Sending an `external_id` again creates nothing
(`EVENT_STATUS_DUPLICATE`). The runs of one call share one trace. Each run fails with the code
`connection.not_found`.

## 6. Look at the web client

- <http://localhost:8080/activity>: the runs of the period, the failure rate, and `Demo SYS-OBS` among the
  workflows that fail most.
- Its link opens the history; open a run to see the successful trigger and the failed reaction.

## 7. Read the record of a run

The API gives the inputs and outputs that the history screen does not show:

```sh
curl -s http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"YOUR_EMAIL","password":"YOUR_PASSWORD","session":"bearer"}'
curl -s http://localhost:8080/api/v1/runs/RUN_ID -H 'Authorization: Bearer TOKEN'
curl -s 'http://localhost:8080/api/v1/stats' -H 'Authorization: Bearer TOKEN'
```

To show that a finished run cannot be rewritten, use the `psql` commands of
[criterion 2](../features/sys-obs.md#2-finished-runs-are-never-rewritten).

## 8. Metrics

```sh
curl -s http://localhost:9464/metrics | grep area_
```

`area_runs_total{status="failed"}` counts the runs of step 5, after 10 s at most.

## 9. Grafana

Open <http://localhost:3000>, user `admin`, password: the value of `GRAFANA_ADMIN_PASSWORD`. It is applied
when the Grafana volume is created.

1. **AREA - Overview** (home page): every service up, the runs of the last 24 hours and where to look.
2. **AREA - Platform**: gateway and gRPC traffic, job queue, containers, PostgreSQL, Redis.
3. **AREA - Product**: users, workflows, success rate, runs per day, the failing workflow (named by the end
   of its identifier), runs per provider.
4. **AREA - Runs**: the failed runs, filtered by status or error code. Click a `trace_id` and choose "Trace
   of this run" (Tempo). Click a `run_id` and choose "Logs of this run" (Loki), where the `run finished` line
   is.

## With successful runs (real accounts)

**This path was not run when this page was written.** Create the OAuth applications of
[GitHub](../providers/github.md) and [Discord](../providers/discord.md) and connect both services, as in the
[MVP demo](mvp-demo.md#before-the-demo). Point the trigger at a public repository of yours, wait for the
first poll (it only records the existing issues), then open an issue. The run should succeed and feed the
success rate and the duration panels.

## Stop

```sh
docker compose --profile observability down        # add -v to erase the data as well
```
