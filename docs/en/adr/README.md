# Architecture decision records (ADR)

French translation: [README.md](../../fr/adr/README.md). This English page is the reference.

Each notable architecture decision has an **ADR** (Architecture Decision Record): context, real alternatives,
decision, consequences, status and date. An option is rejected *for this project*, not because it would be bad
in general. A decision can be replaced by a later ADR that records the reason and the cost of the change; an
accepted ADR is never rewritten, it is marked "Superseded by".

Format: `NNNN-short-title.md`, increasing numbers. The file names of the ADRs written in French before
2026-12-10 are kept as they were: other documents and the code refer to them.

| No. | Title | Status | Date | Superseded by |
|---|---|---|---|---|
| [0001](0001-technologie-serveur.md) | Application server technology: Go | Accepted | 2026-11-30 | - |
| [0002](0002-technologie-client-mobile.md) | Mobile client technology: Expo (React Native) | Accepted | 2026-12-01 | - |
| [0003](0003-modele-moteur-workflows.md) | Workflow engine model: a bounded graph validated on save | Proposed | 2026-12-01 | - |
| [0004](0004-persistance-postgresql.md) | Persistence: PostgreSQL, third-party tokens encrypted by the application | Proposed | 2026-12-01 | - |
| [0005](0005-client-web.md) | Web client: React + Vite (SPA) | Accepted | 2026-12-08 | - |
| [0006](0006-hooks-detection-deduplication.md) | Hooks: detection, scheduling and deduplication of events | Proposed | 2026-12-01 | - |
| [0008](0008-image-publication-and-deployment.md) | Image publication and deployment | Proposed | 2026-12-14 | - |
| [0010](0010-work-queue-river.md) | Work queue: River | Accepted | 2026-12-10 | - |
| [0011](0011-architecture-microservices-grpc.md) | Server architecture, HTTP gateway and gRPC microservices | Partially superseded | 2026-12-05 | [0010](0010-work-queue-river.md) (partially) |
| [0012](0012-api-http-openapi-scalar.md) | HTTP API, net/http, OpenAPI written first and Scalar documentation | Proposed | 2026-12-05 | - |
| [0013](0013-observabilite-otel-grafana-glitchtip.md) | Observability, OpenTelemetry, Grafana (LGTM) and GlitchTip | Proposed | 2026-12-05 | - |
| [0014](0014-technology-stack.md) | Final technology stack | Proposed | 2026-12-11 | - |
| [0015](0015-provider-manifests.md) | Providers declared by manifests | Proposed | 2026-12-13 | - |
| [0017](0017-service-identity-and-webhooks.md) | Service identity for background calls, and incoming webhooks | Proposed | 2026-12-14 | - |

## Numbers not used

- **0007** (storage of third-party tokens and key rotation) and **0009** (single storage of runs, shared by
  SYS-OBS, AI-REVIEW and ENG-RETRY) were reserved by the task breakdown ([plan/taches.md](../plan/taches.md)) and
  have not been written.
- **0016** has never been used.

These numbers are never reused.
