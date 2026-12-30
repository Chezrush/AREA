> **Traduction** de [`adr/0017-service-identity-and-webhooks.md`](../../en/adr/0017-service-identity-and-webhooks.md). En cas d'écart, la version anglaise fait foi.

# ADR 0017 : Identité de service pour les appels en arrière-plan, et webhooks entrants

- **Statut** : Proposé
- **Date** : 2026-12-14
- **Décideurs** : à confirmer par le groupe
- **Jalon** : après le MVP (aucune des deux décisions n'est implémentée)
- **Remplace** : -
- **Remplacé par** : -

Les deux questions portent sur un appelant qui n'est pas un utilisateur connecté : l'un de nos services qui
travaille en arrière-plan, ou un tiers qui nous envoie un événement. Cet ADR complète
l'[ADR 0011](0011-architecture-microservices-grpc.md) (confiance entre services) et
l'[ADR 0006](0006-hooks-detection-deduplication.md) (les webhooks comme seconde façon de détecter des
événements).

## Contexte

**Entre services.** `gateway` signe un jeton Ed25519 de 60 secondes qui nomme l'utilisateur, et chaque
service refuse un appel sans lui (`server/internal/platform/authtoken`). Le polling, l'exécution d'une
étape et la mise à jour d'un hook ont lieu hors de toute requête d'utilisateur, donc ces méthodes sont
déclarées anonymes et prennent `user_id` dans la requête :

| Appelé | Méthodes anonymes en arrière-plan | Déclarées dans |
|---|---|---|
| `connector` | `Poll`, `Execute`, `IngestWebhook`, `Subscribe`, `Unsubscribe`, `CheckConnections` | `server/cmd/connector/main.go` |
| `engine` | `SetHook`, `RecordEvents`, `LatestRuns` | `server/cmd/engine/main.go` |
| `workflow` | `GetVersion` | `server/cmd/workflow/main.go` |

gRPC n'est pas chiffré (`server/internal/platform/grpcx`). Seul le réseau privé protège ces appels :
Compose ne publie aucun port gRPC, et dans un déploiement seul le proxy rejoint le réseau partagé
(`compose.prod.yaml`). Tout ce qui est déjà à l'intérieur de ce réseau pourrait exécuter une réaction pour
n'importe quel utilisateur. Depuis
[#655](https://github.com/Chezrush/AREA/issues/655), ce réseau est `services`, que seuls rejoignent
`gateway`, les services internes et quelques outils de développement
([architecture](../architecture/README.md), section 8). La section 17 du contrat de code demande le jeton signé, c'est donc une
exception connue à cette section.

**Événements entrants.** Chaque action du catalogue est interrogée par polling (`detection: poll` dans les
manifestes). Les contrats pour les webhooks existent (`IngestWebhook`, `Subscribe`, `Unsubscribe`,
`RecordEvents`) et Traefik route `/hooks` vers `gateway` (`deploy/traefik/dynamic.yml`), mais `gateway`
n'a pas de handler pour cela et `connector` répond `UNIMPLEMENTED`. Seul `RecordEvents` est implémenté,
sans appelant. (Le « webhook » Discord est sortant : c'est la façon dont une réaction poste un message.)

## Alternatives : comment un service prouve qui il est

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **A. Réseau privé seulement** (aujourd'hui) | Aucun code, aucune clé | Aucune preuve de l'appelant ; un conteneur compromis peut agir pour n'importe quel utilisateur |
| **B. Un secret partagé par les services** | Très simple | Chaque détenteur peut se faire passer pour tous les autres et rien ne les distingue |
| **C. Une paire de clés Ed25519 par service appelant** | Réutilise `authtoken` ; fonctionne dans Compose, l'exécution de référence, et dans Kubernetes | Trois paires de clés à distribuer et à renouveler ; du code dans chaque appelant et chaque appelé |
| **D. mTLS dans l'application** | Chiffre et authentifie l'appelant | Notre propre autorité de certification et son renouvellement à exploiter |
| **E. mTLS par un maillage de services** | Aucun code applicatif (prévu dans l'ADR 0011) | Kubernetes seulement : Compose n'a plus aucune protection |

## Alternatives : comment un webhook entre

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **Polling seulement** (aujourd'hui) | Aucune adresse publique nécessaire ; la démo locale fonctionne telle quelle | Délai jusqu'à l'intervalle de polling ; consomme les quotas des fournisseurs |
| **`gateway` relaie la livraison brute à `connector`**, qui vérifie la signature | Garde un seul service public, et le code des fournisseurs dans `connector` | Un saut interne de plus ; `gateway` traite du trafic non authentifié |
| **`gateway` vérifie la signature** | Rejette un appel falsifié un saut plus tôt | Met du code de fournisseur hors de `connector` (contrat section 18) |
| **Traefik route `/hooks` vers `connector`** | Aucun relais | Un deuxième service exposé (contrat section 1.2), et du traitement HTTP dans un service gRPC |

## Décision (proposée)

1. **Identité de service : C**, avec E ajouté pour le chiffrement quand des manifestes Kubernetes
   existeront. Un appel en arrière-plan porte un jeton court au format de `authtoken`, qui nomme
   l'appelant, l'appelé (audience) et l'utilisateur pour lequel il travaille. Chaque service liste quel
   appelant peut appeler quelle méthode. **Tant que cela n'est pas construit, A reste en vigueur**, et une
   nouvelle méthode anonyme doit être justifiée dans son contrat `.proto`.
2. **Webhooks : `gateway` relaie, `connector` vérifie.** `gateway` transmet les en-têtes, la requête et le
   corps tels quels à `IngestWebhook`, avec une limite de taille. Le module du fournisseur vérifie la
   signature avant de lire le corps, puis `connector` appelle `RecordEvents`, si bien qu'une livraison et un
   polling partagent une seule règle de déduplication. Le polling reste le choix par défaut.

## Conséquences

**Positives**

- Un service qui ne détient aucune clé ne peut plus appeler les méthodes protégées, et `connector` peut
  distinguer `engine` d'un autre appelant.
- Un webhook ne crée jamais un second chemin vers un run : la contrainte d'unicité sur `hook_events` le
  couvre.

**Négatives et ouvertes**

- Un `engine` compromis pourrait toujours nommer n'importe quel utilisateur : il travaille pour tous. C
  limite qui peut appeler, pas pour qui.
- La section 17 du contrat n'accepte une identité d'utilisateur que depuis un jeton émis par `gateway`. C
  fait émettre un jeton à d'autres services, donc la section doit être amendée, avec deux approbations.
- `IngestWebhook` porte un fournisseur mais pas de hook, alors que `RecordEvents` a besoin d'un hook.
  `connector` a besoin d'une table qui associe un abonnement à son hook ; elle n'existe pas.
- `/hooks` est hors de `/v1` et absent de `openapi.yaml` : la section 7 du contrat doit être amendée, ou la
  route déplacée.
- Un fournisseur ne peut atteindre qu'une adresse publique, donc une démo locale d'un webhook demande un
  tunnel.

## Comment vérifier

Aujourd'hui : `gateway` ne répond à aucune route sous `/hooks`, et les méthodes anonymes sont les listes
des trois fichiers `main.go` ; `server/internal/platform/authtoken/grpc_test.go` montre que les autres
méthodes refusent un appel sans jeton. Une fois construit, cet ADR est mis à jour avec un test pour un
appelant falsifié et un pour une livraison falsifiée et une rejouée.
