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
| [0003](0003-modele-moteur-workflows.md) | Modèle du moteur de workflows : graphe borné validé à l'enregistrement | Partiellement remplacé | 2026-12-01 | [0025](0025-workflow-graph-storage.md) (en partie) |
| [0004](0004-persistance-postgresql.md) | Persistance : PostgreSQL, jetons tiers chiffrés côté application | Partiellement remplacé | 2026-12-01 | [0026](0026-persistence-as-built.md) (en partie) |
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
| [0018](0018-back-office-separate-site.md) | Back-office sur un site séparé | Accepté | 2026-12-19 | - |
| [0019](0019-area-ui-component-library.md) | Bibliothèque de composants d'interface AREA | Accepté | 2026-12-22 | - |
| [0020](0020-ownership-and-teams.md) | Propriété des AREA, et équipes | Accepté | 2026-12-21 | - |
| [0021](0021-assisted-account-access.md) | Accès assisté au compte d'un utilisateur | Accepté | 2026-12-21 | - |
| [0022](0022-service-mesh-istio-with-kubernetes.md) | Service mesh : Istio, introduit avec Kubernetes | Accepté | 2026-12-21 | - |
| [0023](0023-mobile-platform-capabilities.md) | Client mobile : alternatives écartées, widgets et surfaces en direct | Proposé | 2026-12-21 | - |
| [0024](0024-authentication-built-by-the-team.md) | Authentification écrite par l'équipe | Accepté | 2026-12-21 | - |
| [0025](0025-workflow-graph-storage.md) | Stockage du graphe des workflows et modèle du moteur tels que construits | Proposé | 2026-12-21 | - |
| [0026](0026-persistence-as-built.md) | Persistance telle que construite : un rôle par service, chiffrement des jetons et gestion de la clé | Proposé | 2026-12-21 | - |
| [0027](0027-identity-library.md) | Lib d'identité, second facteur et rôles de plateforme | Proposé | 2026-12-26 | - |
| [0028](0028-mobile-passkeys.md) | Les passkeys dans l'application mobile | Proposé | 2026-12-29 | - |
| [0029](0029-share-images.md) | Images de partage dessinées par la gateway | Proposé | 2026-12-31 | - |
| [0030](0030-public-pages.md) | Des pages publiques écrites à la construction, sans script | Proposé | 2026-12-31 | - |

## Numéros non utilisés

- **0007** (stockage des jetons tiers et rotation de clé) et **0009** (stockage unique des exécutions, partagé par
  SYS-OBS, AI-REVIEW et ENG-RETRY) ont été réservés par le découpage en tâches ([plan/taches.md](../plan/taches.md))
  et n'ont pas été écrits.
- **0016** n'a jamais été utilisé.

Ces numéros ne sont jamais réutilisés.

## Décisions qui n'ont pas encore d'ADR

- Stockage des jetons tiers et rotation de clé (le numéro 0007 était réservé) : le code chiffre avec une seule clé et n'a aucune rotation. L'écart et les questions ouvertes sont dans l'[ADR 0026](0026-persistence-as-built.md) ; aucune décision n'est prise.
- Stockage des runs et rôle de rétention (le numéro 0009 était réservé) : aucun rôle ne peut aujourd'hui supprimer un run terminé, ce qui bloque les critères d'effacement de SEC-GDPR. L'[ADR 0026](0026-persistence-as-built.md) le liste ; rien n'est décidé.
- Rôles et administration, cités par le scénario QS-08 : couverts par l'[ADR 0018](0018-back-office-separate-site.md), l'[ADR 0020](0020-ownership-and-teams.md) et l'[ADR 0021](0021-assisted-account-access.md) ; rien n'est construit.
