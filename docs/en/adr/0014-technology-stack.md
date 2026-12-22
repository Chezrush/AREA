# ADR 0014: Final technology stack

- **Status**: Proposed, accepted when the group approves the pull request that adds it
- **Date**: 2026-12-11
- **Deciders**: the group
- **Milestone**: MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

The technology choices are spread over several ADRs written during the planning milestone and the
first week of the MVP. Some are accepted, others are still marked as proposed, although the code and
the code contract already rely on them. Before building the MVP, the group needs one place that says
which technologies are final, for the MVP and the final product.

This ADR confirms technologies. It does not replace the comparisons and measurements of the ADRs it
cites, and it does not settle design questions that are still open in them.

## Options considered

1. **Leave the choices where they are** and move each ADR to "accepted" one by one. Nothing says what
   the whole stack is, and several statuses have stayed unchanged for a week.
2. **One ADR that confirms the stack** and links to the evidence. One review settles it, and a reader
   finds the whole stack on one page.
3. **Reopen the choices.** No new evidence invalidates them, and the MVP is three days away.

## Decision

Option 2. The stack is the following. Versions are those of the
[code contract](../CODE_CONTRACT.md), section 3.

| Layer | Choice | Rejected for this project | Evidence (status before this ADR) |
|---|---|---|---|
| Server language | Go 1.27 | Rust, Python, TypeScript | [ADR 0001](0001-technologie-serveur.md) (accepted) |
| Server shape | HTTP gateway and gRPC services by domain | Modular monolith, grpc-gateway, Connect | [ADR 0011](0011-architecture-microservices-grpc.md) (proposed) |
| Public API | `net/http`, OpenAPI 3.0.3 written first, `oapi-codegen`, Scalar | Fiber, chi, Gin, Echo | [ADR 0012](0012-api-http-openapi-scalar.md) (proposed) |
| Database | PostgreSQL 18, `pgx`, `sqlc`, `goose` | MySQL, MariaDB, MongoDB, SQLite | [ADR 0004](0004-persistance-postgresql.md) (proposed) |
| Work queue | River, on PostgreSQL | Asynq, NATS JetStream, RabbitMQ, hand-written table | [ADR 0010](0010-work-queue-river.md) (accepted) |
| Cache and counters | Redis 8, never a source of truth | - | [ADR 0010](0010-work-queue-river.md) (accepted) |
| Web client | React 19, Vite 8, TypeScript, single-page application | Next.js, Vue, Svelte | [ADR 0005](0005-client-web.md) (accepted) |
| Mobile client | Expo (React Native), Android required, iOS as a bonus | React Native without Expo, SwiftUI | [ADR 0002](0002-technologie-client-mobile.md) (accepted) |
| JavaScript tooling | pnpm 12 workspace, Biome 2 | ESLint, Prettier | code contract, section 10 |
| Entry point and runtime | Traefik, Docker Compose; Kubernetes as an additional target | - | [ADR 0011](0011-architecture-microservices-grpc.md), code contract, section 1 |
| Observability | OpenTelemetry, Prometheus, Loki, Tempo, Grafana, GlitchTip | Sentry, metrics only | [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md) (proposed) |

Accepting this ADR accepts the technologies of ADR 0004, 0011, 0012 and 0013.

Not decided here, and still to be accepted on their own: the workflow engine model
([ADR 0003](0003-modele-moteur-workflows.md)) and hook detection
([ADR 0006](0006-hooks-detection-deduplication.md)).

## Consequences

- **Positive**: one reference for the stack; a member can start a service or a client without waiting.
- **Negative**: changing a technology now needs a new ADR that states the reason and the cost.
- **Cost of the stack already known**: several services mean more to build and deploy than a monolith,
  and River is still at a `0.x` version.
- **To do**: the web client work in progress uses npm and ESLint; it has to move to pnpm and Biome, or
  this ADR and the code contract have to be amended.
