# ADR 0013: Observability, OpenTelemetry, Grafana (LGTM) and GlitchTip

- **Status**: Proposed, to be validated by the group
- **Date**: 2026-12-05
- **Deciders**: val (Chezrush, owner of SYS-OBS), to be confirmed in session
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -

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
