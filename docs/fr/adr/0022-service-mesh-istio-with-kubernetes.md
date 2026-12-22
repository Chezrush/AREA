> **Traduction** de [`adr/0022-service-mesh-istio-with-kubernetes.md`](../../en/adr/0022-service-mesh-istio-with-kubernetes.md). En cas d'écart, la version anglaise fait foi.

# ADR 0022 : Service mesh : Istio, introduit avec Kubernetes

- **Statut** : Accepté
- **Date** : 2026-12-21
- **Décideurs** : le groupe
- **Jalon** : Final Product (SYS-K8S)
- **Remplace** : -
- **Remplacé par** : -

Cette décision **n'est pas mesurée**. Elle consigne un choix du groupe et les conditions dans
lesquelles il tient. Un spike doit la mesurer avant le début du travail Kubernetes (voir Conséquences).

## Contexte

L'[ADR 0011](0011-architecture-microservices-grpc.md) dit que le TLS mutuel « viendra du service mesh en
Kubernetes (SYS-K8S), sans code applicatif », et son suivi se termine par « Only the service mesh
remains to be done ». Il ne nomme aucun mesh. L'[ADR 0017](0017-service-identity-and-webhooks.md) reprend
la même idée comme option E, « mTLS from a service mesh », avec l'inconvénient « Kubernetes only: Compose
keeps no protection », et propose C (une paire de clés par service appelant) « with E added for
encryption when Kubernetes manifests exist ».

Comment les services se font confiance aujourd'hui :

- `gateway` signe un jeton Ed25519 de 60 secondes qui nomme l'utilisateur (`server/internal/platform/authtoken`).
  Chaque service refuse un appel sans ce jeton, sauf les méthodes anonymes listées dans
  `server/cmd/*/main.go` : les méthodes de session d'`identity`, et les méthodes d'arrière-plan de
  `connector`, `engine` et `workflow` (tableau dans l'ADR 0017).
- gRPC n'est pas chiffré : `server/internal/platform/grpcx` se connecte avec `insecure.NewCredentials()`,
  et son commentaire renvoie déjà au mTLS du mesh. Chaque service écoute sur `:50051`
  (`GRPC_ADDR`). Seul le réseau privé de Compose protège ces appels : `compose.yaml` publie
  Traefik, et lie les autres ports publiés (PostgreSQL, Redis, Grafana, GlitchTip, Mailpit,
  métriques d'engine, tableau de bord de Traefik) à `127.0.0.1`.
- Les health checks lancent `/service -healthcheck`, qui appelle `grpc.health.v1` sur `GRPC_ADDR`.

Il n'existe aucun manifeste Kubernetes (pas de `deploy/k8s`) et aucune mention d'un produit de mesh dans
le code ni dans la documentation. L'invariant 9 du contrat de code fait de Docker Compose le runtime de
référence ; les manifestes Kubernetes sont une cible supplémentaire. La cible de déploiement est un VPS
partagé avec un autre projet, où staging et production partagent déjà la mémoire et le disque
([ADR 0008](0008-image-publication-and-deployment.md), [déploiement](../deployment.md)). Le dépôt
n'indique ni la mémoire ni le CPU de cette machine.

## Pourquoi cette décision mérite un ADR

Un mesh change la façon dont chaque pod démarre, dont les health checks atteignent un service et dont le
trafic est tracé. Il ajoute un plan de contrôle à exploiter sur une machine déjà partagée. L'ADR 0011 et
l'ADR 0017 en dépendent tous deux sans le nommer.

## Options considérées

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **Pas de mesh** : jeton signé et réseau privé seulement | Rien à ajouter ; même comportement en Compose et en Kubernetes | Laisse le manque que nomme l'ADR 0011 ; le trafic reste en clair entre les nœuds ; rien ne prouve le service appelant pour les méthodes anonymes |
| **mTLS dans l'application** (option D de l'ADR 0017) | Fonctionne en Compose, le runtime de référence | Notre propre autorité de certification, émission et renouvellement, dans chaque service Go, exploités par une seule personne |
| **Un mesh plus léger, comme Linkerd** | Même mTLS sans code applicatif ; présenté comme plus léger | Plus léger sur ce VPS reste à mesurer, pas à supposer ; le groupe a prévu Istio et n'a pas le temps d'évaluer deux meshes avant le Final Product |
| **Politiques réseau eBPF avec chiffrement, comme Cilium** | Politique réseau et chiffrement au niveau du nœud | Remplace le plugin réseau du cluster, un changement plus large ; reste à vérifier s'il prouve l'appelant par service comme un mesh |
| **Istio** (retenu) | mTLS et identité de charge de travail sans code applicatif ; règles par identité de service et par méthode gRPC ; deux modes de plan de données pour s'adapter à la machine | Un plan de contrôle et des proxys à faire tourner ; coût mémoire inconnu sur cette machine |

Les deux premières sont écartées parce qu'elles laissent le manque ouvert ou le déplacent dans notre
code. Linkerd et Cilium ne sont pas écartés sur leurs mérites : ils ne sont pas le plan, et le spike ne
mesure qu'Istio.

## Décision

**Istio est le service mesh. Il est introduit avec les manifestes Kubernetes (SYS-K8S), pas avant.**

- Docker Compose reste le runtime de référence et n'a pas de mesh. En Compose, le jeton signé et le
  réseau privé restent la protection, comme le dit l'ADR 0017.
- En Kubernetes, Istio fournit le TLS mutuel entre les pods du produit.
- Le mode du plan de données, sidecar ou ambient, **reste ouvert** jusqu'au spike.
- Traefik reste le point d'entrée (ADR 0011). La façon dont il rejoint le mesh fait partie du travail
  Kubernetes.

## Conséquences

**Contrat de code** : aucun changement tant que Kubernetes n'existe pas. `grpcx` garde sa connexion en
clair : le mesh chiffre entre les pods, pas l'application.

**Identité des services** ([ADR 0017](0017-service-identity-and-webhooks.md)) : le mTLS authentifie le
*service* appelant, pas l'utilisateur. Le jeton de `gateway` nomme toujours l'utilisateur et reste
exigé ; le mesh ne remplace ni lui ni l'option C. En Kubernetes, des règles Istio peuvent limiter quel
service peut appeler les méthodes anonymes d'arrière-plan, ce qui comble une partie du manque de
l'option A, là seulement. Les règles qui portent sur une méthode gRPC demandent un proxy de couche 7 (un
sidecar, ou un waypoint en mode ambient) : le spike doit le vérifier.

**Observabilité** ([ADR 0013](0013-observabilite-otel-grafana-glitchtip.md)) : les services gardent
leurs traces OpenTelemetry. La télémétrie du mesh, si elle est activée, ne doit pas les dupliquer ; à
régler avec SYS-OBS.

**Health checks** : `/service -healthcheck` doit continuer à fonctionner sous mTLS strict en Kubernetes.
La façon dont les sondes traversent le mesh dépend du mode, donc le spike les teste.

**Coût accepté** : un système de plus à installer, mettre à jour et déboguer, pour une équipe de quatre
avec une seule personne à l'exploitation. Istio n'apporte aucun point du catalogue par lui-même ; il
sert SYS-K8S et la sécurité des appels internes.

**Ensuite, avant le travail Kubernetes** : un spike sur cette application, mode sidecar contre mode
ambient, qui mesure la latence ajoutée à un appel gRPC interne et la mémoire ajoutée par pod et par
nœud. Ses résultats vont dans le dépôt. S'ils montrent qu'Istio ne tient pas sur le VPS, un nouvel ADR
remplace celui-ci (Linkerd ou l'absence de mesh étant les premiers candidats).

## ADR liés

- [ADR 0008](0008-image-publication-and-deployment.md) : le VPS partagé
- [ADR 0011](0011-architecture-microservices-grpc.md) : confiance entre services, mesh annoncé
- [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md) : traces et métriques
- [ADR 0017](0017-service-identity-and-webhooks.md) : identité des services, option E
