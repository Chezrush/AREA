> **Traduction** de [`adr/0013-observabilite-otel-grafana-glitchtip.md`](../../en/adr/0013-observabilite-otel-grafana-glitchtip.md). En cas d'écart, la version anglaise fait foi.

# ADR 0013 : Observabilité, OpenTelemetry, Grafana (LGTM) et GlitchTip

- **Statut** : Proposé, à valider par le groupe
- **Date** : 2026-12-05
- **Décideurs** : val (Chezrush, porteur de SYS-OBS), à confirmer en séance
- **Jalon** : MVP
- **Remplace** : —
- **Remplacé par** : —
- **Mis à jour** : 2026-12-21, les métriques de run passent par le client Prometheus et le profil d'observabilité n'est pas déployé (dernière section) ; la décision ne change pas

## Contexte

Avec des microservices (ADR 0011), une requête traverse plusieurs processus : sans corrélation, on ne
peut pas expliquer une panne. SYS-OBS (val) demande de rendre observables les runs et l'état du
système. Le groupe veut **Grafana** pour construire ses vues, et un **suivi des erreurs** de type
Sentry. Aucune donnée ne doit sortir de l'infrastructure sans être déclarée (SEC-GDPR, raph).

## Alternatives réelles

| Option | Contre, pour ce projet |
|---|---|
| **OpenTelemetry → Prometheus, Loki, Tempo → Grafana** | Plusieurs composants à opérer en production |
| Prometheus + Grafana seuls | Métriques uniquement : ni journaux centralisés ni traces, impossible de suivre un run d'un service à l'autre |
| Sentry SaaS | Données envoyées chez un tiers, à justifier dans SEC-GDPR |
| Sentry auto-hébergé | Une quarantaine de conteneurs (Kafka, ClickHouse...) et 16 Go de RAM recommandés : irréaliste sur nos machines et pour la soutenance |
| **GlitchTip** (compatible avec les SDK Sentry) | Moins de fonctionnalités que Sentry (pas de replay, performance limitée) |

## Décision

- Les services s'instrumentent avec **OpenTelemetry** (standard ouvert, indépendant de l'outil de
  stockage) : traces HTTP (`otelhttp`) et gRPC (`otelgrpc`) avec propagation du contexte W3C entre
  services, métriques, et journaux `log/slog` envoyés par le pont `otelslog`.
- Stockage et visualisation : **Prometheus** (métriques), **Loki** (journaux), **Tempo** (traces),
  **Grafana**. En développement, l'image tout-en-un **`grafana/otel-lgtm`** les regroupe en un
  conteneur. En Kubernetes (SYS-K8S), ils seront déployés séparément.
- Suivi des erreurs : **GlitchTip** auto-hébergé, en un conteneur (`all_in_one`) avec sa propre base
  PostgreSQL. Les services utilisent le SDK officiel **sentry-go** : passer à Sentry ne demanderait que
  de changer le DSN. La collecte est restreinte : ni informations utilisateur, ni cookies, ni corps, ni
  paramètres de requête, et les en-têtes sensibles sont filtrés.
- Les journaux restent écrits en JSON sur la sortie standard, avec `request_id`, `trace_id` et
  `span_id`, que l'export soit actif ou non.
- Tout est **désactivé par défaut** : l'export OpenTelemetry démarre seulement si
  `OTEL_EXPORTER_OTLP_ENDPOINT` est défini, le suivi des erreurs seulement si un DSN est défini. Les
  conteneurs d'observabilité sont dans le profil Compose `observability`.

## Conséquences

**Positives**

- Une trace relie la requête HTTP de la gateway à l'appel gRPC d'`identity`, et un clic mène de la trace
  à ses journaux (vérifié : traces `GET /health` dans Tempo, journaux d'`identity` dans Loki).
- Aucune donnée d'observabilité ne quitte la machine.
- Les vues Grafana pourront être versionnées dans le dépôt (provisioning) pour SYS-OBS.

**Négatives, compromis assumés**

- Deux outils au lieu d'un : Grafana pour l'état et les tendances, GlitchTip pour regrouper les erreurs.
- `grafana/otel-lgtm` est une image de développement, sans haute disponibilité ni rétention maîtrisée :
  elle ne convient pas en production.
- Le client web et le client mobile ne sont pas encore instrumentés (SDK Sentry côté client, avec le
  même GlitchTip).

## Mise à jour du 2026-12-21 : métriques de run et production

La décision reste en vigueur. Le code s'en écarte sur trois points.

- Les métriques de run (#206) ne passent pas par OpenTelemetry. Le worker d'`engine` sert
  `area_runs_total` et `area_run_duration_seconds` avec le client Prometheus
  (`github.com/prometheus/client_golang`) sur `GET /metrics`, port 9464
  (`server/internal/engine/metrics/metrics.go`, `compose.yaml`). Les traces et les logs utilisent toujours
  OpenTelemetry.
- Rien dans le dépôt ne collecte encore ces métriques : pas de configuration de scrape, ni de fichier de
  provisioning Grafana, donc pas de tableau de bord versionné.
- Le profil `observability` n'existe que dans `compose.yaml`. `compose.prod.yaml` et `deploy/` ne lancent
  ni Grafana (LGTM) ni GlitchTip, et ne publient pas le port des métriques : l'observabilité n'est pas
  déployée en production.

## Mise à jour du 2026-12-22 : métriques lues dans les runs

Elle remplace le premier point de la mise à jour du 2026-12-21. C'est `engine-api`, et non plus le
worker d'`engine`, qui sert `area_runs_total` et `area_run_duration_seconds` sur le port 9464. Elles
sont lues à chaque collecte dans les runs enregistrés (#377) : un redémarrage ne les remet plus à zéro.
La collecte, les tableaux de bord et la production restent comme décrit plus haut.
