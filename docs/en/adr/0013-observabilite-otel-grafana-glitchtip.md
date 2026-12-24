# ADR 0013: Observability, OpenTelemetry, Grafana (LGTM) and GlitchTip

- **Status**: Proposed, to be validated by the group
- **Date**: 2026-12-05
- **Deciders**: val (Chezrush, owner of SYS-OBS), to be confirmed in session
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -
- **Updated**: 2026-12-21, run metrics use the Prometheus client, and the observability profile is not deployed (first update below); the decision does not change;
  2026-12-24, `grafana/otel-lgtm` is replaced by one container per component

## Context

With microservices (ADR 0011), a request crosses several processes: without correlation, a failure
cannot be explained. SYS-OBS (val) asks to make runs and the state of the system observable. The group
wants **Grafana** to build its views, and Sentry-style **error tracking**. No data must leave the
infrastructure without being declared (SEC-GDPR, raph).

## Options considered

| Option | Against, for this project |
|---|---|
| **OpenTelemetry → Prometheus, Loki, Tempo → Grafana** | Several components to operate in production |
| Prometheus + Grafana alone | Metrics only: no centralised logs and no traces, impossible to follow a run from one service to another |
| Sentry SaaS | Data sent to a third party, to be justified in SEC-GDPR |
| Self-hosted Sentry | About forty containers (Kafka, ClickHouse...) and 16 GB of RAM recommended: unrealistic on our machines and for the defence |
| **GlitchTip** (compatible with the Sentry SDKs) | Fewer features than Sentry (no replay, limited performance) |

## Decision

- The services are instrumented with **OpenTelemetry** (open standard, independent of the storage
  tool): HTTP (`otelhttp`) and gRPC (`otelgrpc`) traces with W3C context propagation between services,
  metrics, and `log/slog` logs sent through the `otelslog` bridge.
- Storage and visualisation: **Prometheus** (metrics), **Loki** (logs), **Tempo** (traces),
  **Grafana**. In development, the all-in-one image **`grafana/otel-lgtm`** groups them in one
  container. In Kubernetes (SYS-K8S), they will be deployed separately.
- Error tracking: self-hosted **GlitchTip**, in one container (`all_in_one`) with its own PostgreSQL
  database. The services use the official **sentry-go** SDK: moving to Sentry would only require
  changing the DSN. Collection is restricted: no user information, no cookies, no body, no request
  parameters, and sensitive headers are filtered.
- Logs stay written as JSON on standard output, with `request_id`, `trace_id` and `span_id`, whether
  export is active or not.
- Everything is **disabled by default**: OpenTelemetry export starts only if
  `OTEL_EXPORTER_OTLP_ENDPOINT` is set, error tracking only if a DSN is set. The observability
  containers are in the Compose profile `observability`.

## Consequences

**Positive**

- A trace links the gateway's HTTP request to the gRPC call to `identity`, and one click leads from the
  trace to its logs (verified: `GET /health` traces in Tempo, `identity` logs in Loki).
- No observability data leaves the machine.
- The Grafana views can be versioned in the repository (provisioning) for SYS-OBS.

**Negative, accepted trade-offs**

- Two tools instead of one: Grafana for state and trends, GlitchTip to group errors.
- `grafana/otel-lgtm` is a development image, with no high availability and no controlled retention: it
  is not suitable for production.
- The web client and the mobile client are not yet instrumented (Sentry SDK on the client side, with the
  same GlitchTip).

## Update of 2026-12-21: run metrics and production

The decision stands. The code differs from it on three points.

- The run metrics (#206) do not go through OpenTelemetry. The `engine` worker serves
  `area_runs_total` and `area_run_duration_seconds` with the Prometheus client
  (`github.com/prometheus/client_golang`) on `GET /metrics`, port 9464
  (`server/internal/engine/metrics/metrics.go`, `compose.yaml`). Traces and logs still use OpenTelemetry.
- Nothing in the repository collects these metrics yet: no scrape configuration, and no Grafana
  provisioning file, so no versioned dashboard.
- The `observability` profile exists only in `compose.yaml`. `compose.prod.yaml` and `deploy/` start
  neither Grafana (LGTM) nor GlitchTip, and do not publish the metrics port: observability is not
  deployed in production.

## Update of 2026-12-22: run metrics read from the runs

It replaces the first point of the update of 2026-12-21. `engine-api`, and no longer the `engine`
worker, serves `area_runs_total` and `area_run_duration_seconds` on port 9464. They are read at scrape
time from the recorded runs (#377), so a restart no longer resets them. Collection, dashboards and
production are still as described above.

## Update of 2026-12-24: one container per component

It replaces the all-in-one image `grafana/otel-lgtm` of the decision, and the second point of the update of
2026-12-21. The choice of OpenTelemetry, Prometheus, Loki, Tempo, Grafana and GlitchTip stands.

The `observability` profile now starts Grafana Alloy (OTLP reception, container logs, probes of each
service), Prometheus, Loki, Tempo, Grafana, `postgres-exporter`, `redis-exporter` and cAdvisor, next to
GlitchTip. Their configuration, the data sources and four dashboards are committed in
`deploy/observability/`.

**Why**: SYS-OBS asks for dashboards that come up with the stack. With one container per component, each
configuration is a committed file (scrape targets, retention of 15 days for metrics and 7 for logs and
traces, data sources, dashboards), the logs of every container and the state of the database, of Redis and
of the containers are collected, and the parts are the ones that would be deployed separately later.

**Cost**: eight containers instead of one, eight more image versions to maintain, more memory. Services
read their logs to Loki from their standard output: Alloy drops the logs received over OTLP, which would
double them.

**Access to data**: Grafana connects to PostgreSQL with the role `grafana`, which can only read. Each
service publishes `stats_*` views in its own schema and grants them to that role; it reads no table, so no
address, name or token. `engine.stats_run_history` holds run identifiers, no user identifier. The views are
a second way into a schema besides the service's gRPC contract, limited to aggregates and to that history.
`postgres-exporter` uses a separate role, `metrics` (`pg_monitor`).

**Limits**

- Alloy mounts the Docker socket, which gives full control of the host, and cAdvisor mounts host
  directories: the profile is for developer machines only. Production still starts none of it.
- The run counters are computed from the database: purging runs would lower them, which Prometheus reads as
  a reset. Nothing purges runs today.
- The former `lgtm-data` volume is left unused; it is not removed automatically.

See [SYS-OBS](../features/sys-obs.md).
