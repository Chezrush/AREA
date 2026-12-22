> **Traduction** de [`adr/README.md`](../../en/adr/README.md). En cas d'écart, la version anglaise fait foi.

# Journal des décisions d'architecture (ADR)

Chaque décision d'architecture notable fait l'objet d'un **ADR** (Architecture Decision Record) : contexte,
vraies alternatives, décision, conséquences, statut et date. Une option écartée l'est *pour ce projet*, pas
parce qu'elle serait mauvaise en général. Une décision peut être remplacée par un ADR ultérieur qui documente la
raison et le coût du changement ; un ADR accepté n'est jamais réécrit, il passe en « Remplacé par ».

Format : `NNNN-titre-court.md`, numérotation croissante. Les noms de fichiers des ADR écrits en français avant
le 2026-12-10 sont conservés : d'autres documents et le code y renvoient.

| N° | Titre | Statut | Date | Remplacé par |
|---|---|---|---|---|
| [0001](0001-technologie-serveur.md) | Technologie du serveur applicatif : Go | Accepté | 2026-11-30 | - |
| [0002](0002-technologie-client-mobile.md) | Technologie du client mobile : Expo (React Native) | Accepté | 2026-12-01 | - |
| [0003](0003-modele-moteur-workflows.md) | Modèle du moteur de workflows : graphe borné validé à l'enregistrement | Proposé | 2026-12-01 | - |
| [0004](0004-persistance-postgresql.md) | Persistance : PostgreSQL, jetons tiers chiffrés côté application | Proposé | 2026-12-01 | - |
| [0005](0005-client-web.md) | Client web : React + Vite (SPA) | Accepté | 2026-12-08 | - |
| [0006](0006-hooks-detection-deduplication.md) | Hooks : détection, planification et déduplication des événements | Proposé | 2026-12-01 | - |
| [0008](0008-image-publication-and-deployment.md) | Publication des images et déploiement | Proposé | 2026-12-14 | - |
| [0010](0010-work-queue-river.md) | File de travail : River | Accepté | 2026-12-10 | - |
| [0011](0011-architecture-microservices-grpc.md) | Architecture du serveur, gateway HTTP et microservices gRPC | Partiellement remplacé | 2026-12-05 | [0010](0010-work-queue-river.md) (en partie) |
| [0012](0012-api-http-openapi-scalar.md) | API HTTP, net/http, OpenAPI écrit d'abord et documentation Scalar | Proposé | 2026-12-05 | - |
| [0013](0013-observabilite-otel-grafana-glitchtip.md) | Observabilité, OpenTelemetry, Grafana (LGTM) et GlitchTip | Proposé | 2026-12-05 | - |
| [0014](0014-technology-stack.md) | Stack technologique finale | Proposé | 2026-12-11 | - |
| [0015](0015-provider-manifests.md) | Fournisseurs déclarés par des manifestes | Proposé | 2026-12-13 | - |
| [0017](0017-service-identity-and-webhooks.md) | Identité de service pour les appels en arrière-plan, et webhooks entrants | Proposé | 2026-12-14 | - |

## Numéros non utilisés

- **0007** (stockage des jetons tiers et rotation de clé) et **0009** (stockage unique des exécutions, partagé par
  SYS-OBS, AI-REVIEW et ENG-RETRY) ont été réservés par le découpage en tâches ([plan/taches.md](../plan/taches.md))
  et n'ont pas été écrits.
- **0016** n'a jamais été utilisé.

Ces numéros ne sont jamais réutilisés.
