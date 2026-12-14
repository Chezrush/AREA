# Journal des décisions d'architecture (ADR)

Chaque décision d'architecture notable fait l'objet d'un **ADR** (Architecture Decision Record) :
contexte, vraies alternatives, décision, conséquences, statut et date. Une option écartée l'est
*pour ce projet*, pas parce qu'elle serait mauvaise en général. Une décision peut être remplacée
par un ADR ultérieur qui documente la raison et le coût du changement.

Format : `NNNN-titre-court.md`, numérotation croissante.

| N° | Titre | Statut | Date | Remplacé par |
|---|---|---|---|---|
| [0001](0001-technologie-serveur.md) | Technologie du serveur applicatif : Go | Accepté | 2026-11-30 | — |
| [0002](0002-technologie-client-mobile.md) | Technologie du client mobile : Expo (React Native) | Accepté | 2026-12-01 | — |
| [0003](0003-modele-moteur-workflows.md) | Modèle du moteur de workflows : graphe borné validé à l'enregistrement | Proposé | 2026-12-01 | — |
| [0004](0004-persistance-postgresql.md) | Persistance : PostgreSQL, jetons tiers chiffrés côté application | Proposé | 2026-12-01 | — |
| [0005](0005-client-web.md) | Client web : React + Vite (SPA) | Accepté | 2026-12-08 | — |
| [0006](0006-hooks-detection-deduplication.md) | Hooks : détection, planification et déduplication | Proposé | 2026-12-01 | — |
| [0008](0008-image-publication-and-deployment.md) | Image publication and deployment | Proposé | 2026-12-14 | — |
| [0010](0010-work-queue-river.md) | Work queue: River | Accepté | 2026-12-10 | — |
| [0011](0011-architecture-microservices-grpc.md) | Architecture du serveur : gateway HTTP et microservices gRPC | Partiellement remplacé | 2026-12-05 | [0010](0010-work-queue-river.md) (file de tâches) |
| [0012](0012-api-http-openapi-scalar.md) | API HTTP : net/http, OpenAPI écrit d'abord, documentation Scalar | Proposé | 2026-12-05 | — |
| [0013](0013-observabilite-otel-grafana-glitchtip.md) | Observabilité : OpenTelemetry, Grafana (LGTM) et GlitchTip | Proposé | 2026-12-05 | — |
| [0014](0014-technology-stack.md) | Final technology stack | Proposé | 2026-12-11 | — |
| [0015](0015-provider-manifests.md) | Providers declared by manifests | Proposé | 2026-12-13 | — |
| [0017](0017-service-identity-and-webhooks.md) | Service identity for background calls, and incoming webhooks | Proposé | 2026-12-14 | — |

## À venir (jalon Plan)

Numéros réservés par le découpage en tâches (`doc/plan/taches.md`) :

- **0007** Stockage des jetons tiers et rotation de clé.
- **0009** Stockage unique des exécutions (partagé par SYS-OBS, AI-REVIEW et ENG-RETRY).
- **Méthode de gestion de projet** et outils.
- Resynchronisation du miroir Epitech.
