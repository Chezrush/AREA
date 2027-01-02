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
| [0003](0003-modele-moteur-workflows.md) | Workflow engine model: a bounded graph validated on save | Partially superseded | 2026-12-01 | [0025](0025-workflow-graph-storage.md) (partially) |
| [0004](0004-persistance-postgresql.md) | Persistence: PostgreSQL, third-party tokens encrypted by the application | Partially superseded | 2026-12-01 | [0026](0026-persistence-as-built.md) (partially) |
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
| [0018](0018-back-office-separate-site.md) | Back-office on a separate site | Accepted | 2026-12-19 | - |
| [0019](0019-area-ui-component-library.md) | AREA UI component library | Accepted | 2026-12-22 | - |
| [0020](0020-ownership-and-teams.md) | Ownership of AREAs, and teams | Accepted | 2026-12-21 | - |
| [0021](0021-assisted-account-access.md) | Assisted access to a user's account | Accepted | 2026-12-21 | - |
| [0022](0022-service-mesh-istio-with-kubernetes.md) | Service mesh: Istio, introduced with Kubernetes | Accepted | 2026-12-21 | - |
| [0023](0023-mobile-platform-capabilities.md) | Mobile client: alternatives rejected, and widgets and live surfaces | Proposed | 2026-12-21 | - |
| [0024](0024-authentication-built-by-the-team.md) | Authentication built by the team | Accepted | 2026-12-21 | - |
| [0025](0025-workflow-graph-storage.md) | Workflow graph storage and engine model as built | Proposed | 2026-12-21 | - |
| [0026](0026-persistence-as-built.md) | Persistence as built: one role per service, token encryption and key management | Proposed | 2026-12-21 | - |
| [0027](0027-identity-library.md) | Identity library, second factor and platform roles | Proposed | 2026-12-26 | - |
| [0028](0028-mobile-passkeys.md) | Passkeys in the mobile app | Proposed | 2026-12-29 | - |
| [0029](0029-share-images.md) | Share images drawn by the gateway | Proposed | 2026-12-31 | - |
| [0030](0030-public-pages.md) | Public pages written at build time, without a script | Proposed | 2026-12-31 | - |

## Numbers not used

- **0007** (storage of third-party tokens and key rotation) and **0009** (single storage of runs, shared by
  SYS-OBS, AI-REVIEW and ENG-RETRY) were reserved by the task breakdown ([plan/taches.md](../plan/taches.md)) and
  have not been written.
- **0016** has never been used.

These numbers are never reused.

## Decisions still without an ADR

- Storage of third-party tokens and key rotation (number 0007 was reserved): the code encrypts with one key and has no rotation. The gap and the open questions are in [ADR 0026](0026-persistence-as-built.md); no decision is taken yet.
- Storage of runs and the retention role (number 0009 was reserved): finished runs cannot be deleted by any role today, which blocks the erasure criteria of SEC-GDPR. [ADR 0026](0026-persistence-as-built.md) lists it; nothing is decided.
- Roles and administration, cited by scenario QS-08: covered by [ADR 0018](0018-back-office-separate-site.md), [ADR 0020](0020-ownership-and-teams.md) and [ADR 0021](0021-assisted-account-access.md); none of it is built.
