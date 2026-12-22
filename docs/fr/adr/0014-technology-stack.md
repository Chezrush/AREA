> **Traduction** de [`adr/0014-technology-stack.md`](../../en/adr/0014-technology-stack.md). En cas d'écart, la version anglaise fait foi.

# ADR 0014 : Stack technologique finale

- **Statut** : Proposé, accepté quand le groupe approuve la pull request qui l'ajoute
- **Date** : 2026-12-11
- **Décideurs** : le groupe
- **Jalon** : MVP
- **Remplace** : -
- **Remplacé par** : -
- **Mis à jour** : 2026-12-21, le « À faire » est fait et les versions du tableau sont vérifiées (dernière section) ; la décision ne change pas

## Contexte

Les choix technologiques sont répartis sur plusieurs ADR écrits pendant le jalon de planification et la
première semaine du MVP. Certains sont acceptés, d'autres sont encore marqués comme proposés, bien que le
code et le contrat de code s'appuient déjà sur eux. Avant de construire le MVP, le groupe a besoin d'un
seul endroit qui dise quelles technologies sont définitives, pour le MVP et pour le produit final.

Cet ADR confirme des technologies. Il ne remplace pas les comparaisons et les mesures des ADR qu'il cite,
et il ne règle pas les questions de conception qui y restent ouvertes.

## Options considérées

1. **Laisser les choix où ils sont** et passer chaque ADR à « accepté » un par un. Rien ne dit quelle est
   la stack entière, et plusieurs statuts sont restés inchangés pendant une semaine.
2. **Un seul ADR qui confirme la stack** et renvoie aux preuves. Une seule relecture règle la question, et
   un lecteur trouve toute la stack sur une page.
3. **Rouvrir les choix.** Aucune preuve nouvelle ne les invalide, et le MVP est dans trois jours.

## Décision

Option 2. La stack est la suivante. Les versions sont celles du
[contrat de code](../CODE_CONTRACT.md), section 3.

| Couche | Choix | Écarté pour ce projet | Preuve (statut avant cet ADR) |
|---|---|---|---|
| Langage du serveur | Go 1.27 | Rust, Python, TypeScript | [ADR 0001](0001-technologie-serveur.md) (accepté) |
| Forme du serveur | Gateway HTTP et services gRPC par domaine | Monolithe modulaire, grpc-gateway, Connect | [ADR 0011](0011-architecture-microservices-grpc.md) (proposé) |
| API publique | `net/http`, OpenAPI 3.0.3 écrit d'abord, `oapi-codegen`, Scalar | Fiber, chi, Gin, Echo | [ADR 0012](0012-api-http-openapi-scalar.md) (proposé) |
| Base de données | PostgreSQL 18, `pgx`, `sqlc`, `goose` | MySQL, MariaDB, MongoDB, SQLite | [ADR 0004](0004-persistance-postgresql.md) (proposé) |
| File de travail | River, sur PostgreSQL | Asynq, NATS JetStream, RabbitMQ, table écrite à la main | [ADR 0010](0010-work-queue-river.md) (accepté) |
| Cache et compteurs | Redis 8, jamais une source de vérité | - | [ADR 0010](0010-work-queue-river.md) (accepté) |
| Client web | React 19, Vite 8, TypeScript, application monopage | Next.js, Vue, Svelte | [ADR 0005](0005-client-web.md) (accepté) |
| Client mobile | Expo (React Native), Android requis, iOS en bonus | React Native sans Expo, SwiftUI | [ADR 0002](0002-technologie-client-mobile.md) (accepté) |
| Outillage JavaScript | espace de travail pnpm 12, Biome 2 | ESLint, Prettier | contrat de code, section 10 |
| Point d'entrée et exécution | Traefik, Docker Compose ; Kubernetes comme cible additionnelle | - | [ADR 0011](0011-architecture-microservices-grpc.md), contrat de code, section 1 |
| Observabilité | OpenTelemetry, Prometheus, Loki, Tempo, Grafana, GlitchTip | Sentry, métriques seules | [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md) (proposé) |

Accepter cet ADR accepte les technologies des ADR 0004, 0011, 0012 et 0013.

Non décidés ici, et restant à accepter séparément : le modèle du moteur de workflows
([ADR 0003](0003-modele-moteur-workflows.md)) et la détection des hooks
([ADR 0006](0006-hooks-detection-deduplication.md)).

## Conséquences

- **Positives** : une référence pour la stack ; un membre peut démarrer un service ou un client sans
  attendre.
- **Négatives** : changer une technologie demande désormais un nouvel ADR qui énonce la raison et le coût.
- **Coût de la stack déjà connu** : plusieurs services demandent plus de travail à construire et à déployer
  qu'un monolithe, et River est encore en version `0.x`.
- **À faire** : le travail en cours sur le client web utilise npm et ESLint ; il doit passer à pnpm et
  Biome, ou bien cet ADR et le contrat de code doivent être amendés.

## Mise à jour du 2026-12-21 : « À faire » terminé, versions vérifiées

La décision reste en vigueur.

- Le « À faire » ci-dessus est fait : le client web utilise pnpm et Biome. `web/package.json` lance
  `biome check` et ne contient pas ESLint, le `package.json` racine épingle `pnpm@12.29.0`, et
  `pnpm-lock.yaml` est commité. Les seuls `package-lock.json` restants sont dans les spikes et les PoC
  sous `docs/en/`.
- Versions vérifiées le 2026-12-21 dans `server/go.mod`, `compose.yaml`, `.mise.toml` et les
  `package.json`, pour ces lignes : Go 1.27, PostgreSQL 18 (`postgres:18-alpine`), `pgx` 5.13.0,
  `sqlc` 1.31.1, `goose` 3.30.2, River 0.51.2, Redis 8 (`redis:8-alpine`), React 19 (web 19.3.1, mobile
  19.3.0), Vite 8.4.2, TypeScript 7.0.2, Expo ~58.1.3, pnpm 12.29.0, Biome 2.6.10 et Traefik v3.8.
- Kubernetes, cité comme cible supplémentaire, n'est pas commencé : le dépôt ne contient aucun manifeste.
- La ligne observabilité n'a pas été vérifiée dans son ensemble ; voir la mise à jour de
  l'[ADR 0013](0013-observabilite-otel-grafana-glitchtip.md) pour ce qui diffère.
