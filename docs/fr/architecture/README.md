# Vue d'ensemble de l'architecture

> **Traduction** de [`docs/en/architecture/README.md`](../../en/architecture/README.md). En cas d'écart, la version anglaise fait foi.

Chaque affirmation est marquée **Construit** (sur `main`, démontrable) ou **Prévu** (décidé ou proposé,
pas encore écrit). Les règles qui s'imposent au code sont dans le
[contrat de code](../CODE_CONTRACT.md), les raisons des choix dans les [ADR](../adr/README.md), et la
stack technique est résumée dans l'[ADR 0014](../adr/0014-technology-stack.md).

## 1. Le produit en un paragraphe

AREA est un serveur d'automatisation. L'utilisateur connecte des services tiers et compose des
workflows : une Action détectée par un hook lance une ou plusieurs REActions, avec au plus une
condition. Le serveur porte toute la logique métier. Les clients web et mobile présentent les données
et envoient des requêtes à l'API publique, rien d'autre.

## 2. Vue du système

```mermaid
flowchart TB
    web["Web (SPA React)"] -->|HTTPS| traefik
    mobile["Mobile (Expo)"] -->|HTTPS| traefik
    traefik["Traefik"] -->|"/api"| gateway["gateway (REST)"]
    traefik -->|"/"| static["fichiers statiques du web"]
    gateway -->|gRPC| identity
    gateway -->|gRPC| workflow
    gateway -->|gRPC| api["engine api"]
    gateway -->|gRPC| connector
    workflow -->|gRPC GetCatalog| connector
    workflow -->|gRPC SetHook| api
    scheduler["engine scheduler"]
    worker["engine worker"] -->|"gRPC Poll, Execute"| connector
    worker -->|gRPC GetVersion| workflow
    connector -->|HTTPS| providers["API tierces"]
    identity --> db[("PostgreSQL : un schéma et un rôle par service")]
    workflow --> db
    api --> db
    scheduler --> db
    worker --> db
    connector --> db
    gateway --> redis[("Redis : caches et compteurs")]
```

Traefik, `gateway`, PostgreSQL, Redis, Mailpit et tous les services internes tournent, et tous les
appels du schéma sont faits. Redis ne contient aujourd'hui que les compteurs de limitation de la
gateway ; aucun cache n'existe. Le tableau ci-dessous dit ce que chaque service fait aujourd'hui.

## 3. Services et responsabilités

| Service | Responsabilité | Données possédées | État |
|---|---|---|---|
| `gateway` | Seul point d'entrée public : API REST, référence d'API, santé, vérification de session, jeton interne signé. Aucune logique métier | aucune | **Construit** : santé, contrat et référence d'API, validation de chaque requête contre le contrat, inscription, confirmation par e-mail, connexion, déconnexion et `me` (session en cookie `__Host-` ou en jeton bearer), réauthentification, routes du second facteur, vérification de la session sur chaque route qui en demande une, jeton interne signé ; le catalogue (`/about.json`), les routes des connexions et le retour OAuth ; les routes des workflows ; les routes de l'historique des runs. **Prévu** : les points d'accès `/hooks` |
| `identity` | Comptes, confirmation par e-mail, OIDC, sessions | schéma `identity` | **Construit** : inscription, confirmation par e-mail, connexion et sessions opaques ; OIDC est **prévu** |
| `workflow` | Workflows, versions immuables, validation structurelle à l'enregistrement | schéma `workflow` | **Construit** : créer, modifier, lire, lister, activer, désactiver et supprimer des workflows, une version immuable par enregistrement, contrôles à l'enregistrement (§ 4.1) et envoi du hook de chaque changement à `engine` (§ 4.2) |
| `engine` | Un binaire, trois modes : `api` (runs et historique), `scheduler` (hooks dus), `worker` (étapes) | schéma `engine`, dont la file de tâches | **Construit** : `SetHook` enregistre les hooks, `RecordEvents` enregistre les événements et crée les runs (aucun service ne l'appelle encore), `ListRuns`, `CountRuns` et `GetRun` lisent l'historique des runs, le scheduler met en file les polls des hooks dus, le worker les traite et exécute les étapes. `ReplayRun` relance un run en échec à partir de son nœud en échec |
| `connector` | Fournisseurs, OAuth 2.0 délégué, jetons chiffrés, catalogue, `Poll` et `Execute`, filtrage des appels sortants | schéma `connector` | **Construit** : santé gRPC, catalogue, schéma et chiffrement des jetons, connexion OAuth 2.0 (code d'autorisation, PKCE), rafraîchissement des jetons à l'usage, `Poll` et `Execute` avec clés d'idempotence ; six fournisseurs : Discord, GitHub, Google, Microsoft, Spotify et Twitch, plus AI et Text, qui se passent de compte. **Prévu** : `IngestWebhook`, `Subscribe` et `Unsubscribe`, déclarés dans le contrat gRPC et non implémentés |
| client web | Builder et écrans de gestion | aucune | **Construit**, en anglais et en français, servi sur `/` : inscription, confirmation par e-mail, connexion, déconnexion, la page des services (catalogue et connexion OAuth), un builder qui crée un workflow, la liste des workflows avec activation et désactivation, et l'historique des runs d'un workflow. Modifier et supprimer un workflow depuis le web ne sont pas construits |
| client mobile | Liste, active, désactive et montre l'historique. Ne construit jamais de workflow | aucune | **Construit**, en anglais et en français : adresse du serveur, inscription, connexion, déconnexion, la liste des workflows avec activation et désactivation, et l'historique des runs d'un workflow |

Deux règles valent pour tous les services. Un service n'importe jamais le paquet d'un autre et ne lit
jamais le schéma d'un autre. Seul `connector` parle aux fournisseurs et déchiffre leurs jetons ;
`identity` envoie les e-mails de confirmation et de sécurité par un relais SMTP (Mailpit en
développement, Resend en production).

## 4. Ce qui se passe aujourd'hui (Construit)

1. Traefik écoute sur le port 8080 (`HTTP_PORT`) et envoie `/api/*` à la gateway en retirant `/api`.
2. `GET /api/health` fait appeler par la gateway, en parallèle, le service de santé gRPC d'`identity`,
   `connector`, `workflow`, `engine` (mode `api`), `engine-scheduler` et `engine-worker`. Elle répond
   `200` quand chaque entrée est `ok` et `503` sinon, avec une entrée par service et une nommée
   `database` :
   - Toute la vérification a un seul délai, `GATEWAY_HEALTH_TIMEOUT` (800 ms par défaut, jamais plus de
     900 ms) : la réponse arrive en moins d'une seconde même quand une dépendance ne répond plus.
   - La gateway n'a aucun identifiant de base de données. Chaque service teste PostgreSQL avec son
     propre rôle, sur une connexion gardée pour cela, quand on l'interroge sur le nom de service de
     santé gRPC `database`. `database` échoue quand un service qui sert ne l'atteint pas, ou quand aucun
     service ne peut répondre.
   - Le nom de service de santé vide, que sondent les vérifications de santé de Docker, ne dépend pas
     de la base : une panne ne marque pas les conteneurs comme malades.
   - Une entrée en échec porte un code gRPC ou un état de santé, jamais un message d'erreur. La cause
     d'une panne de base est dans les journaux du service.

   Pour la voir échouer : `docker compose stop postgres`, puis `curl -i http://localhost:8080/api/health`.
3. `GET /api/openapi.yaml` sert le contrat et `GET /api/docs` sa référence navigable (Scalar), sauf en
   production, qui répond `404` sur les deux.
4. Chaque réponse porte `X-Request-ID`. Les erreurs sont en `application/problem+json` (RFC 9457).
5. Un test valide les réponses réelles contre le contrat : le code ne peut pas s'en écarter.
6. Traefik envoie aussi `/hooks/*` à la gateway, chemin inchangé. Aucun point d'accès de hook
   n'existe encore.
7. Au démarrage, `db-init` crée un rôle et un schéma PostgreSQL par service, puis
   `<service> migrate` s'exécute une fois avec ce rôle. `identity`, `connector`, `workflow` et `engine`
   créent des tables.

8. `POST /api/v1/auth/register` fait vérifier les valeurs par `identity`, qui enregistre le compte avec
   un hachage argon2id du mot de passe et un jeton de confirmation, puis envoie le lien par SMTP
   (Mailpit en développement). Si le mail ne part pas, le compte est supprimé et la réponse est `503`.
9. `POST /api/v1/auth/confirm` prend le jeton et le mot de passe de l'inscription : un lien seul ne
   confirme pas un compte que quelqu'un d'autre a créé avec l'adresse. Un mot de passe faux laisse le
   lien utilisable. Un jeton ne sert qu'une fois et expire après `IDENTITY_CONFIRMATION_TTL` (24 h).
   Inscrire une adresse dont le compte n'a jamais été confirmé remplace ce compte.
10. `engine api` sert `SetHook` : `workflow` envoie l'état complet voulu du hook d'un workflow avec une
    révision, et une révision plus ancienne ou égale ne change rien. Réactiver le hook ou changer son
    déclencheur vide le curseur de poll et rend le prochain poll dû tout de suite. Un hook ne change
    jamais d'utilisateur.
11. `engine scheduler` prend les hooks dus toutes les `ENGINE_SCHEDULER_TICK` (`FOR UPDATE SKIP LOCKED`),
    repousse leur prochain poll d'un intervalle et met en file une tâche poll unique par hook, dans une
    transaction qui n'appelle aucun tiers. Le worker traite ces tâches (point 13).
12. `engine api` sert `ListRuns` et `GetRun` à un appelant connecté par la gateway : les runs de
    l'utilisateur, du plus récent au plus ancien, paginés par un curseur sur la date de création et l'id,
    et un run avec ses étapes. Le run d'un autre utilisateur répond `NOT_FOUND`. La gateway sert les
    deux en HTTP, et demande à `workflow`, en un seul appel `DescribeVersions`, les noms, numéros de
    version et nœuds qu'`engine` n'envoie pas. `GET /v1/runs` liste les runs de tous les workflows de
    l'utilisateur, filtrés par workflow, statut, groupe, période et nom de workflow (`q`, que `workflow`
    résout avec `FindByName`) ; les filtres se cumulent. Le groupe `attention` réunit les runs qui
    attendent l'utilisateur ou ont échoué sur une connexion à renouveler, et `review` ceux qui sont
    suspendus, refusés ou expirés. `GET /v1/runs/counts` compte les mêmes runs (`CountRuns`), sans les
    filtres de statut et de groupe. Un run d'un workflow supprimé reste dans les deux, sans nom. Quand
    `workflow` ne répond pas en une seconde, `GET /v1/runs` liste les runs sans noms, versions ni nœuds ; seul
    `q` en a besoin, et répond alors `503`. Un run
    qui sera réessayé porte `nextRetryAt`, stocké dans `runs.next_retry_at`.
13. `engine worker` traite un poll : il appelle `Poll` sur `connector` hors de toute transaction, puis
    enregistre les nouveaux événements, leurs runs et leurs premières étapes avec le curseur suivant dans
    une seule transaction, sauf si le curseur a bougé entre-temps (il repolle alors). Le premier poll ne
    pose que la base.
14. `engine worker` exécute une étape : il lit le graphe du run auprès de `workflow`, remplace les
    références d'une réaction et appelle `Execute` sur `connector` avec la clé `run_id:node_id`, hors de
    toute transaction. Une transaction enregistre ensuite l'étape et met la suivante en file, ou termine le
    run. Une valeur manquante ou une erreur définitive font échouer l'étape et le run ; une erreur
    passagère est réessayée, et les fait échouer au dernier essai. Les nœuds que le run n'atteindra pas
    sont enregistrés `skipped` dans la même transaction, avec la raison : `previous_failed`, ou
    `branch_not_taken` pour l'autre branche d'une condition. Quand le fournisseur a répondu, l'étape garde
    le statut HTTP, un code d'une liste fermée et l'attente demandée : `connector` les envoie dans un
    détail `ProviderFailure`, et jamais le texte du fournisseur, qui peut citer un jeton. Quand le graphe
    lui-même n'a pas pu être lu, le run en échec n'a aucune étape `skipped` : `gateway` complète `skippedSteps`
    avec les nœuds qui n'en ont pas. Deux exécutions du même essai sont départagées sous le verrou du run : la
    seconde à finir n'enregistre rien et ne met rien en file.
15. `engine worker` tranche une condition : il cherche la valeur de son unique référence, la compare au
    littéral (`equals`, `not_equals`, `contains`, `gt` et `lt` sur des nombres finis, `exists`, `is_empty`) et
    suit l'arête `true` ou `false`. `is_empty` est vrai pour une valeur manquante et pour un texte vide. Une
    branche vide termine le run en `succeeded` ; avec les opérateurs qui comparent, une valeur manquante le
    fait échouer, comme un texte comparé comme un nombre.
16. Une erreur passagère d'une étape est réessayée par l'engine lui-même, sans broker : l'essai raté est
    enregistré dans `run_steps` (`retrying`, numéro d'essai, cause), le run passe en `retrying`, et l'essai
    suivant est une nouvelle tâche planifiée après un délai croissant (`ENGINE_STEP_MAX_ATTEMPTS`,
    `ENGINE_STEP_RETRY_DELAY`, `ENGINE_STEP_RETRY_FACTOR`, `ENGINE_STEP_RETRY_MAX_DELAY`), plus long si le
    fournisseur l'a demandé. Chaque essai envoie la même clé `run_id:node_id`. L'heure et l'erreur de
    chaque essai d'une étape réessayée sont gardées dans `run_step_attempts`. Quand un run échoue, après
    son dernier essai ou tout de suite pour une erreur qu'un nouvel essai ne peut pas corriger, la transaction
    qui le termine écrit aussi une ligne de `dead_letters` : le run et le nœud en échec. L'erreur, les essais et
    les entrées restent dans `run_steps`, où mène la ligne. `GET /v1/dead-letters` les liste et
    `GET /v1/dead-letters/{deadLetterId}` ajoute les entrées. Un worker d'une version antérieure à cette table,
    de retour après un retour arrière, fait échouer des runs sans cette ligne : rejouer un tel run la crée, et
    d'ici là la liste ne le montre pas.
17. `engine api` sert les métriques des runs sur `GET /metrics` au format Prometheus
    (`ENGINE_METRICS_ADDR`) : `area_runs_total{status}` et `area_run_duration_seconds{status}`, de la
    création du run à sa fin. Elles sont lues à chaque collecte dans les runs enregistrés, par les vues
    `stats_run_totals` et `stats_run_duration_buckets` (cache de `ENGINE_METRICS_CACHE_TTL`) :
    l'historique et les métriques ne peuvent pas diverger, et un redémarrage ne perd rien. Chaque
    réplique d'`engine api` sert les mêmes totaux : une requête sur plusieurs prend le `max` des
    instances, jamais la `sum`. Une purge des runs ferait baisser ces compteurs, ce que Prometheus lit
    comme une remise à zéro : rien ne purge les runs aujourd'hui. Le même point d'accès sert la file, lue
    dans la table des tâches : `area_queue_jobs{kind,state}` (tâches achevées exclues ; états `available`,
    `pending`, `running`, `scheduled`, `retry_scheduled`, `retryable`, `cancelled`, `discarded`) et
    `area_queue_oldest_available_age_seconds{kind}`. Le taux d'échec vaut
    `rate(area_runs_total{status="failed"}[5m]) / ignoring(status) sum without(status) (rate(area_runs_total[5m]))`.
18. `GET /v1/stats?from=&to=&workflowId=` donne à un utilisateur les mêmes enregistrements sur une
    période : runs par statut final, taux d'échec (échoués sur terminés), plus longue durée (`longestSeconds`, absente si aucun run n'est
    terminé), durée médiane et 95e centile
    par jour, et les dix workflows qui ont le plus échoué (égalités départagées par identifiant). Les
    jours sont des jours UTC et un run appartient au jour de sa création. La période couvre par défaut
    les 7 derniers jours et au plus 90, sinon `422`. `engine` compte les seuls runs de l'appelant ;
    `gateway` demande les noms à `workflow`, et un workflow supprimé reste au classement sans nom.
    Contrairement aux métriques, qui comptent les runs de tous les utilisateurs, cette réponse ne
    contient jamais le run d'un autre. La page web `/activity` l'affiche.
19. Un run se suit d'un processus à l'autre. Il reçoit un `trace_id` à sa création (`runs.trace_id`), et le
    contexte de trace W3C voyage dans les métadonnées de chaque tâche River : ses étapes appartiennent donc
    à la même trace. Les runs créés par une même relève ou un même appel `RecordEvents` la partagent. Quand
    un run se termine, le worker écrit une ligne `run finished` avec `run_id`, `status`, `duration` et
    `trace_id`.
20. `POST /v1/workflows/{workflowId}/runs` lance un workflow sans événement. `gateway` compte la demande
    (`GATEWAY_RUN_USER_LIMIT` par utilisateur et par fenêtre), `workflow` vérifie avec `PrepareRun` que le
    workflow est activé et que le déclencheur publie chaque valeur donnée, et nomme la version courante avec
    son nœud déclencheur, puis `engine api` crée
    l'événement, le run et sa première tâche d'étape dans une transaction (`StartRun`). Avec une
    `Idempotency-Key`, la même transaction enregistre la clé de l'utilisateur (`run_start_keys`), et `gateway`
    demande d'abord `FindStartedRun` : la même demande reçoit son premier run, même si le workflow a changé
    depuis, et une autre demande répond `409 idempotency.key_reused`. La réponse est `202` avec
    l'identifiant du run : aucune étape n'a encore tourné et, sans worker, le run attend dans la file.
    L'identifiant externe d'un tel événement commence par `demand:` : aucun poll ne le prend pour un des siens.
21. `POST /v1/runs/{runId}/replay` et `POST /v1/dead-letters/{deadLetterId}/replay` rejouent un run en échec
    (`ReplayRun`). Une transaction crée un nouveau run de la même version (`replay_of`), copie les étapes qui
    avaient réussi (`reused`), met en file le nœud en échec et ferme la dead letter ; le run en échec ne change
    pas, et son détail nomme le rejeu (`replayRunId`). Un run est rejoué une seule fois, et un rejeu qui échoue laisse sa propre dead letter. Les réactions
    gardent la clé du premier run, `<id du premier run>:<node_id>`, tout au long de la chaîne : si une réponse
    s'est perdue au retour, `connector` rend les sorties qu'il a gardées au lieu d'agir de nouveau. **Limites** :
    `connector` garde ces sorties pendant `CONNECTOR_EXECUTION_RETENTION` (72 h) ; et quand le fournisseur
    lui-même n'a pas répondu, personne ne sait si une réaction sans idempotence native a eu lieu : la rejouer
    peut donc la répéter, comme un essai automatique. Un worker d'une version antérieure aux rejeux ignore la
    clé du premier run : il ne doit pas tourner à côté de celui-ci. Les liens entre un run et ses rejeux sont
    vérifiés à la validation de la transaction : une transaction peut supprimer toute une chaîne dans n'importe
    quel ordre, mais pas une partie que d'autres nomment encore.
22. `identity`, `connector`, `workflow` et `engine` publient des vues d'agrégats (`stats_*`) dans leur
    propre schéma, accordées au rôle en lecture seule `grafana`, qui ne lit aucune table : comptes
    (`users.last_login_at` est écrit à chaque connexion et alimente le compte des 7 derniers jours),
    connexions par fournisseur et par statut, workflows et runs. Voir [SYS-OBS](../features/sys-obs.md).

### 4.1 Contrôles sur le graphe d'un workflow

**Construit** : la création et la modification d'un workflow lancent ces contrôles, tout comme la méthode
`Validate` de `workflow`, qui n'enregistre rien. Ils lisent le catalogue chez `connector`.
Chaque violation donne un pointeur JSON dans le corps HTTP, un code stable et le nœud en cause ; 20 au
plus sont renvoyées. Les règles sont dans `server/internal/workflow/validation/`, avec leurs tests.

| Règle | Code |
|---|---|
| Exactement un déclencheur | `workflow.no_trigger`, `workflow.second_trigger` |
| Au moins une réaction | `validation.required` |
| Au plus 100 nœuds, déclencheur et condition compris, et 256 Kio pour le graphe dans son encodage protobuf ; contrôlé en premier et signalé seul | `validation.too_long` |
| Au plus 50 références dans une valeur | `validation.too_long` |
| Identifiants de nœud uniques ; `trigger` est celui du déclencheur et d'aucun autre nœud | `workflow.invalid_node_id` (`validation.format` pour un identifiant mal formé) |
| Une arête relie deux nœuds connus ; une arête par nœud et par branche ; `true` ou `false` en sortie de condition, `next` ailleurs ; aucune vers le déclencheur ; une validation est toujours suivie d'un nœud | `workflow.invalid_edge` |
| Les branches ne se rejoignent jamais, pas de cycle, chaque nœud est atteint depuis le déclencheur | `workflow.merge`, `workflow.cycle`, `workflow.unreachable_node` |
| Au plus une condition, donc aucune imbriquée ; chaque branche peut être vide | `workflow.second_condition` |
| Le composant est au catalogue : une action pour le déclencheur, une réaction sinon | `workflow.unknown_component` |
| Les paramètres suivent le schéma du composant : obligatoires, déclarés, type, `enum`, longueurs, bornes, `pattern`, et les formats `email`, `uri`, `uuid`, `date` et `date-time` | `workflow.invalid_param` |
| Une référence nomme une clé publiée par un nœud qui s'exécute toujours avant ; le déclencheur n'en prend aucune ; la valeur d'une condition ou d'une validation est exactement une référence | `workflow.invalid_reference`, `template.syntax` |
| Une validation attend de 1 minute à 30 jours (43200 minutes) ; sans réponse elle est `expired` (par défaut), `rejected` ou `approved` | `validation.invalid` |
| `exists` et `is_empty` ne prennent pas de valeur à comparer, les autres opérateurs en exigent une | `validation.required`, `validation.invalid` |
| Aucun caractère nul : PostgreSQL n'en stocke pas | `validation.invalid` |

Une chaîne qui contient une référence n'est connue qu'à l'exécution : son `enum`, ses longueurs, son
`pattern` et son format ne sont pas contrôlés à l'enregistrement. Un paramètre numérique ou booléen ne
prend pas de référence, car une référence donne du texte.

Ces tailles sont des limites de protection, pas du modèle : elles bornent ce qu'un workflow coûte au
moteur partagé par tous les utilisateurs. Un utilisateur a aussi au plus `WORKFLOW_MAX_PER_USER`
workflows (100 par défaut), activés ou non : au-delà, une création est refusée en
`409 workflow.limit_reached`. Les workflows enregistrés avant ces limites continuent de s'exécuter ;
enregistrer de nouveau leur graphe exige de les respecter, les renommer par `PATCH` non. Chaque
enregistrement ajoute une version du graphe, et les anciennes ne sont pas encore purgées.
`GET /v1/workflows` lit les graphes par lots de 25 et termine une page avant 3 Mio : une page peut donc
contenir moins d'éléments que `limit`.

**La liste et ses résumés.** Une ligne a besoin des données de trois services : le workflow, son dernier
run (`engine`) et ses connexions (`connector`). C'est `workflow` qui les assemble, car il détient la liste,
ses filtres et son curseur : `state=attention` et `counts` dépendent des deux autres services et doivent
être connus avant de découper une page. `gateway` traduit seulement `q` en services dont le nom le contient,
d'après le catalogue ; `workflow` le cherche dans les noms et les descriptions. Les deux ignorent la casse et
les accents. `workflow` lit les workflows de l'appelant sans leur graphe, interroge `engine` (`LatestRuns`)
et `connector` (`CheckConnections`) une fois chacun pour tous, en même temps et pendant une seconde au plus,
filtre, puis lit les graphes de la page. Le nombre d'appels internes ne dépend pas du nombre de workflows, jusqu'à 1000 par utilisateur.

| `summary.attention`, premier cas vrai | Signification |
|---|---|
| `service_missing` | un service n'a jamais été connecté |
| `needs_reauth` | un service n'accepte plus l'accès |
| `failed` | le dernier run a échoué, sur la version courante : modifier le workflow l'efface |
| `none` | rien à faire |

`state=attention` regroupe toutes les valeurs sauf `none`, pour les workflows activés ou en pause. Quand
`engine` ou `connector` ne répond pas à temps, la liste répond quand même, sans `attention` ; seul
`state=attention` répond `503 server.unavailable`. Un curseur porte une empreinte de ses filtres et est
refusé avec d'autres.

### 4.2 Enregistrer un workflow et prévenir le moteur

**Construit**. `workflow` détient l'état voulu de chaque hook. Il valide d'abord sa propre transaction,
puis envoie l'état complet à `engine` avec `SetHook` et une `revision` augmentée à chaque changement du
hook : un état arrivé en retard est ignoré. L'appel à `engine` continue si le client raccroche, dans la
limite de `WORKFLOW_ENGINE_TIMEOUT`.

Un nouveau workflow est activé quand chaque service utilisé est connecté et en pause sinon, sauf si `POST`
donne son état ; le hook d'un workflow en pause est envoyé désactivé. `PUT` remplace le nom et le graphe et crée une version ; une `description` ou un `enabled` absent
garde sa valeur, donc un workflow en pause le reste. `PATCH` change `enabled`, `name` ou `description` sans
version, et n'appelle `engine` que si `enabled` est envoyé.

Un workflow activé a besoin d'une connexion aux services qu'il utilise. `workflow` interroge `connector`
par un seul appel `CheckConnections`, seulement pour les services que la requête met en jeu. Un service
sans authentification ne bloque jamais.

| Requête | Services vérifiés | Quand l'un n'est pas connecté |
|---|---|---|
| `POST` sans `enabled` | tous | enregistré en pause, `201` avec ses `blockers` : un refus ferait perdre le brouillon |
| `POST` avec `enabled: true` | tous | `409` |
| `PATCH` ou `PUT` qui active un workflow en pause | tous | `409` |
| `PUT` ou restauration sur un workflow activé | ceux que son graphe courant n'utilise pas | `409` |
| `PATCH` ou `PUT` avec `enabled: true` sur un workflow activé | ceux que son graphe courant n'utilise pas, donc aucun pour `PATCH` | `409` |
| Toute requête qui laisse le workflow en pause | aucun | |

Le `409 workflow.service_not_connected` a une entrée `errors` par service, `connection.not_found` ou
`connection.needs_reauth`, et rien n'est enregistré. Une connexion perdue depuis fait échouer les runs d'un
workflow activé, pas son édition ni la réparation de son hook. L'état vérifié est celui qui est enregistré :
l'écriture porte la `revision` lue, et recommence quand un autre changement est passé avant.

Quand `connector` est injoignable, une requête qui répondrait `409` répond `503 server.unavailable` et
n'enregistre rien, car la réponse serait une supposition ; `POST` sans `enabled` enregistre le workflow en
pause. Une réponse sur un workflow donne ses services à connecter dans `blockers`, qui attend `connector`
une seconde au plus et est omis au-delà. `connector` n'apprend qu'un fournisseur a révoqué un accès qu'en utilisant le jeton : une telle connexion ne bloque
donc pas avant.

`POST /v1/workflows/{workflowId}/duplicate` crée un workflow en pause, à la version 1, à partir du graphe
courant, avec les contrôles du graphe et les limites d'une création. Sa clé d'idempotence ne couvre que
l'identifiant : une répétition renvoie donc la première copie, même si l'original a changé.

`GET /v1/workflows/{workflowId}/versions` liste les versions sans leur graphe, et
`GET .../versions/{version}` en lit une. `POST .../versions/{version}/restore` est un `PUT` de cet ancien
graphe : il est contrôlé avec le catalogue actuel et devient une nouvelle version. Le nom, la description
et l'état activé n'appartiennent pas à une version, donc ils ne changent pas.

Quand `engine` ne peut pas être prévenu, la requête échoue en `503 server.unavailable` et ce qui a été
enregistré le reste. Répéter la requête renvoie l'état :

| Requête | Après un `503` | En la répétant |
|---|---|---|
| `POST /v1/workflows` | le workflow est enregistré | avec la même `Idempotency-Key`, rien n'est créé et le hook est envoyé ; sans clé, un second workflow est créé |
| `PUT` | la nouvelle version est enregistrée | ajoute une version de plus et envoie le hook |
| `PATCH` avec `enabled` | le changement est enregistré | envoie le hook |
| `DELETE` | rien n'est supprimé, le workflow est désactivé | envoie le hook, puis supprime le workflow |

**Limite** : rien ne renvoie un état en arrière-plan. Tant que la requête n'est pas répétée, `engine`
surveille toujours l'état précédent : un workflow affiché désactivé peut encore s'exécuter. Un workflow
n'est supprimé qu'après acceptation de son hook désactivé par `engine`. Les clés d'idempotence sont
gardées sans expiration : aucune purge n'existe encore.

### 4.3 Partager un workflow

**Construit**. `GET /v1/workflows/{workflowId}/export` donne la version courante sous la forme d'un fichier,
sans aucun compte et sans les valeurs que le catalogue marque comme personnelles. `workflow` lit le
catalogue pour cela : quand il ne peut pas, rien n'est exporté. Le format, ce que prouve son empreinte et
ses limites sont dans [le fichier d'un workflow](../server/area-file-format.md).

`POST /v1/workflows/import` crée un workflow à partir d'un tel fichier, en pause par défaut. Le fichier passe
par les contrôles de 4.1, et l'utilisateur qui l'importe doit avoir connecté chaque service utilisé qui demande un compte.
`workflow` demande ces connexions à `connector` avec le jeton gateway de la requête, qu'il transmet tel quel :
il ne peut pas en signer un pour un autre utilisateur.

Le Store (`GET /v1/store/templates`) sert les [modèles officiels](../server/official-templates.md) : des
fichiers du dépôt, embarqués dans `workflow`, que la table `template_listings` peut dépublier ou mettre à la une.
`POST /v1/store/templates/{slug}/install` crée un workflow à partir de l'un d'eux, avec le code d'un import.

## 5. La vie d'un run (Construit)

D'après l'[ADR 0006](../adr/0006-hooks-detection-deduplication.md),
l'[ADR 0010](../adr/0010-work-queue-river.md) et
l'[ADR 0003](../adr/0003-modele-moteur-workflows.md).

1. Le scheduler réserve les hooks dus (`FOR UPDATE SKIP LOCKED`) et met en file une tâche poll unique
   pour chacun.
2. Un worker appelle `Poll` sur `connector`, hors de toute transaction de base de données.
3. En **une seule** transaction, il enregistre les nouveaux événements (uniques par hook et identifiant
   externe), crée le run, avance le curseur et met en file la première étape. Une occurrence vue deux
   fois ne crée pas de run.
4. Chaque tâche exécute une étape. Son résultat est enregistré avant la mise en file de la suivante.
5. Un nœud condition compare une valeur publiée à un littéral avec une liste fermée d'opérateurs, puis
   suit sa branche `true` ou `false`. Les branches ne se rejoignent jamais.
   Un nœud de validation (`kind: review`) arrête le run : une seule transaction enregistre la valeur et
   l'échéance dans `reviews`, passe le run à `suspended` et ne met rien en file. L'attente n'occupe donc
   aucun worker et survit à un redémarrage ([ADR 0029](../adr/0029-suspended-runs.md)).
   `GET /v1/reviews` liste les validations de l'utilisateur : celles qui attendent, l'échéance la plus proche
   d'abord, ou avec `status=decided` celles déjà décidées, la plus récente d'abord. Chacune donne la valeur,
   son workflow et l'étape qui la recevrait. Une liste coupe la valeur à 1 000 caractères, pour qu'une page
   tienne dans un message gRPC ; `GET /v1/reviews/{reviewId}` la donne en entier.
   `POST /v1/reviews/{reviewId}/approve` et `/reject` y répondent, en une seule transaction qui verrouille le
   run. Une approbation enregistre les sorties du nœud, dont la valeur telle que l'utilisateur a pu la
   modifier, repasse le run à `running` et met l'étape suivante en file. Un refus termine le run en
   `rejected`, ce qui n'est pas un échec : il ne laisse pas de dead letter, et `gateway` donne les étapes
   suivantes comme `not_approved`. La même réponse une seconde fois renvoie la première, et la réponse
   contraire donne `409 review.already_decided`. Un texte modifié est utilisé tel quel : ses références ne
   sont pas remplacées. Seul le client web peut répondre : une session bearer, celle du client mobile,
   reçoit `403 auth.forbidden`.
   Passé son échéance, une validation donne `409 review.expired`. À chaque passage, le scheduler termine les
   validations qui ont dépassé la leur, comme le nœud le dit : le run devient `expired` (par défaut) ou
   `rejected`, ou continue avec la valeur telle quelle (`approved`). Il prend le même verrou qu'une réponse :
   une seule des deux compte. Une échéance passée pendant que le scheduler était arrêté est appliquée à son
   redémarrage. `decidedBy` vaut `user` ou `timeout`.
6. Les références comme `{{ trigger.subject }}` sont remplacées par simple substitution de chaîne. Rien
   de ce que l'utilisateur écrit n'est évalué.

États d'un run : `queued` → `running` → `succeeded`, `failed`, `rejected` ou `expired`, avec
`suspended` (attente d'une revue humaine) et `retrying` entre les deux. Un run terminé est immuable :
un trigger de la base refuse de le modifier ou de le supprimer, et un second refuse d'ajouter, de
modifier ou de supprimer une étape d'un run terminé. Ces triggers protègent contre les bugs de
l'application, pas contre le rôle propriétaire des tables, qui pourrait les supprimer
([ADR 0026](../adr/0026-persistence-as-built.md)). Le moteur pose les huit
états : `rejected` et `expired` sont les fins d'une revue humaine.

## 6. Sémantique d'échec

| Panne | Comportement | État |
|---|---|---|
| Un service interne est arrêté | `/health` répond `503` et la gateway reste joignable | **Construit** |
| La base de données est arrêtée ou injoignable | `/health` répond `503` avec `database` en échec ; les services restent démarrés et se reconnectent à son retour | **Construit** |
| Un tiers est lent ou en erreur | Chaque appel a un délai ; polls et étapes s'exécutent hors de la requête HTTP, l'API reste disponible. Polls et étapes ont des files et des workers séparés : des polls lents ne bloquent pas les étapes | **Construit** (tâches poll et step d'`engine`) ; un test de bout en bout arrête le worker pendant qu'une étape attend sa prochaine tentative et que de nouvelles issues sont ouvertes, puis le relance : chaque run se termine, chaque réaction une seule fois (`server/internal/e2e`) |
| Erreur passagère d'une étape | Réessais bornés à délais croissants ; un effet de bord n'est réessayé que s'il est idempotent ou porte la clé `run_id:node_id` | **Construit** (tâche step d'`engine` ; la clé part à chaque essai) |
| Réessais épuisés | L'étape et le run passent en `failed` avec la cause, chaque essai reste dans leur historique et le run est gardé dans la dead letter store, d'où son utilisateur le rejoue à partir de l'étape en échec | **Construit** ; un test de bout en bout rejoue un run quand le fournisseur répond de nouveau |
| Un worker s'arrête en pleine tâche | La tâche est redonnée : livraison au moins une fois, donc chaque traitement est idempotent. Après un arrêt brutal, cela prend environ trois minutes par défaut ([ADR 0010](../adr/0010-work-queue-river.md)) | **Construit** (tâches poll et step d'`engine`) ; un test de bout en bout arrête le worker pendant qu'une étape attend sa prochaine tentative et que de nouvelles issues sont ouvertes, puis le relance : chaque run se termine, chaque réaction une seule fois (`server/internal/e2e`) |
| Le même événement reçu deux fois | Refusé par une contrainte d'unicité | **Construit** (réception des événements d'`engine`) |
| Une valeur référencée manque | L'étape et le run échouent avec `template.missing_value` et aucune réaction suivante ne s'exécute | **Construit** comme le propose l'ADR 0003 ; le choix reste ouvert, voir § 10 |
| Une valeur dépasse 256 Kio une fois ses références remplacées | L'étape et le run échouent avec `template.too_large`, sans réessai ; la réaction n'est pas appelée et aucune entrée n'est enregistrée | **Construit** |

## 7. Modèle de persistance

Une instance PostgreSQL 18, un schéma et un rôle SQL par service, aucune jointure entre schémas. Les
tables des quatre schémas sont **construites**.

| Schéma | Tables principales |
|---|---|
| `identity` | `users`, `email_confirmations`, `sessions`, `login_challenges`, `enrolment_challenges`, `staff_roles`, `outbox_events`, tables de la file de tâches |
| `connector` | `connections`, `connection_tokens` (chiffrés), `oauth_states`, `executions` |
| `workflow` | `workflows`, `workflow_versions` (jamais modifiées), `idempotency_keys`, `template_listings` |
| `engine` | `hooks`, `hook_events`, `runs`, `run_steps`, `run_step_attempts`, `run_start_keys`, `dead_letters`, `reviews`, tables de la file de tâches |

- Les clés sont des UUIDv7 créés par l'application. Les énumérations sont des `text` avec `CHECK`.
- Les suppressions sont définitives, pour le RGPD : supprimer un utilisateur supprime ses
  confirmations et ses sessions. Aucun point d'accès ne supprime encore un compte (**Prévu**). Seul un
  compte non confirmé est supprimé : quand son e-mail de confirmation ne part pas, ou quand son adresse est inscrite de nouveau.
- Un événement d'identité (second facteur activé, retiré ou réinitialisé, passkey ajoutée ou retirée, rôles de plateforme modifiés) est écrit dans
  `outbox_events` dans la transaction du changement, avec sa tâche dans la file d'`identity` : un
  changement annulé n'émet rien (**Construit** : `authkit/events` ; l'activation et le retrait d'une
  application d'authentification, et l'ajout et le retrait d'une passkey, en émettent, les autres types n'ont pas encore d'émetteur). Un seul événement par type et par clé. La tâche envoie l'e-mail et marque l'événement
  traité. Elle est tentée `IDENTITY_EVENT_MAX_ATTEMPTS` fois (15, environ un jour et demi) ; chaque
  échec est journalisé, le dernier comme une erreur. L'événement reste alors non traité et la tâche
  passe en `discarded` : River supprime ces tâches au bout de 7 jours et **rien ne les rejoue**. La
  livraison est « au moins une fois » : un e-mail repart, avec le même `Message-ID`, quand la réponse
  SMTP qui l'accepte est perdue, ou quand l'envoi ne peut pas être enregistré (le processus s'arrête,
  ou la base reste injoignable pendant trois essais). Supprimer un compte supprime ses événements.
- Un compte garde une langue (`users.locale`), tirée d'`Accept-Language` à l'inscription : anglais ou
  français, anglais si aucune ne convient et pour les comptes antérieurs. Les e-mails d'événement
  l'utilisent. La liste est dans `server/internal/platform/lang` ; ajouter une langue demande une
  entrée à cet endroit et ses modèles d'e-mail, sans migration.
- Les jetons de confirmation et de session ne sont stockés que sous forme de hachage SHA-256
  (**Construit**) : les colonnes contiennent 32 octets. Les sessions sont
  celles de `authkit/session` (**Construit**). Chaque usage prolonge une session : elle s'arrête après
  `IDENTITY_SESSION_IDLE_TTL` sans usage (30 jours par défaut), et au plus tard
  `IDENTITY_SESSION_MAX_TTL` après la connexion (90 jours). Un usage est écrit au plus une fois par
  minute. Une session enregistre son niveau d'assurance ainsi que l'heure et la méthode de son second
  facteur ; une application d'authentification peut être enrôlée (**Construit** :
  [second facteur](../second-factor.md)). La connexion à un tel compte ouvre un défi de connexion, puis la
  session seulement après la seconde étape, au niveau 2 (**Construit** : `authkit/secondfactor`). Une session
  enregistre à son ouverture si elle est destinée au back-office ; elle a alors
  `IDENTITY_BACKOFFICE_SESSION_IDLE_TTL` (30 minutes) et `IDENTITY_BACKOFFICE_SESSION_MAX_TTL`
  (8 heures), et les autres sessions du même compte gardent les leurs. Aucune route n'ouvre encore de
  session de back-office (**Prévu**).
- Une session seule, qui a pu être volée, ne suffit pas pour une action sensible sur le compte
  (**Construit** : `authkit/session`). L'utilisateur doit avoir prouvé son identité sur cette session
  il y a moins de `IDENTITY_REAUTH_WINDOW` (10 minutes) : à son ouverture, ou depuis avec
  `POST /api/v1/auth/reauthenticate`, qui demande le mot de passe ou une passkey. Une preuve refusée ne
  change rien et compte comme une connexion échouée. Sinon `identity` répond `auth.reauthentication_required`
  (`403`). Démarrer, confirmer et retirer une application d'authentification et remplacer les codes de secours
  emploient cette vérification (**Construit**) ; elle est prête pour le changement d'adresse e-mail, la
  suppression du compte, le retrait d'une identité et l'export des données, dont aucun n'existe encore
  (**Prévu**). Le second facteur sera une autre preuve (**Prévu**),
  et un compte sans mot de passe n'a aucun moyen de se réauthentifier tant que la connexion externe
  n'existe pas.
- Les jetons tiers, les autres secrets d'une connexion (comme une URL de webhook) et les vérificateurs
  PKCE sont chiffrés par l'application (**Construit** : `platform/crypto`, enveloppe AES-256-GCM, une
  clé de données par valeur). La clé de chiffrement des clés vient de `CONNECTOR_TOKEN_KEY`, jamais de
  la base. `connector` ne refuse la clé publique de `.env.example` que si `CONNECTOR_ENVIRONMENT` vaut
  autre chose que `development`, sa valeur par défaut : un déploiement doit définir les deux. `key_id`
  note la clé qui a chiffré la ligne. Changer de clé n'est pas encore possible : les lignes chiffrées
  avec l'ancienne ne seraient plus lisibles.
- Un `state` OAuth est stocké sous forme de hachage SHA-256, lié à l'utilisateur qui a lancé le flux,
  expire et est supprimé quand il sert. (**Construit**)
- Le navigateur que l'app mobile ouvre n'a pas de session : le callback ne peut pas vérifier qui revient.
  `POST /api/v1/connections` avec `client: mobile` (#290) démarre un flux qui se termine en deux étapes :
  1. le callback consomme le `state`, garde chiffré le code du fournisseur, ne connecte rien, et ouvre
     l'app avec un `ticket` à usage unique, valable deux minutes ;
  2. l'app envoie le ticket à `POST /api/v1/oauth/finish` avec sa session. Seul l'utilisateur qui a
     démarré le flux peut s'en servir : le code est alors échangé et la connexion enregistrée.

  En une seule étape, le `state` déciderait seul à qui est le compte : un attaquant pourrait envoyer sa
  propre URL d'autorisation et faire relier à son compte celui du lecteur. Ici, le lien
  ouvre l'app du lecteur, qui est refusée avec `connection.invalid_state`, et l'attaquant ne voit pas le
  ticket, tant que c'est bien notre app que le lien ouvre. Un callback rejoué ne trouve plus de `state`,
  car le premier l'a remplacé par le ticket. (**Construit** côté serveur)

  **Limite d'un schéma personnalisé.** N'importe quelle app peut déclarer `area://`. Une app hostile sur le
  téléphone d'une victime peut ouvrir une URL d'autorisation qu'un attaquant a démarrée, recevoir le
  ticket et le remettre à l'attaquant, qui termine avec sa propre session : le compte de la victime est
  alors relié à celui de l'attaquant. La victime voit au plus l'écran de consentement du fournisseur, et
  rien du tout si l'accès était déjà accordé. Les deux étapes n'empêchent pas cela. En production,
  `CONNECTOR_MOBILE_RETURN_URLS` ne doit contenir qu'un lien `https` vérifié, que le système n'ouvre que
  dans notre app.
- L'app n'est ouverte que par les liens de `CONNECTOR_MOBILE_RETURN_URLS` (`area://services` par défaut),
  comparés à l'identique. Celui qui déploie le serveur contrôle la liste ; un client ne fait qu'en
  choisir un (`returnTo`), et `connector` refuse de démarrer avec un lien `http` ou qui a une query. Le
  schéma personnalisé est fait pour le développement : un lien vérifié (Android App Links, iOS Universal
  Links) demande que `/.well-known/assetlinks.json` et `apple-app-site-association` nomment le certificat
  et l'équipe qui signent l'app pour l'hôte du serveur. Le projet ne sert pas encore ces fichiers : la
  limite ci-dessus vaut jusque-là ; le lien `https` remplace ensuite le schéma dans la liste sans changer
  le code. (Liste **construite**, liens vérifiés **non construits**)
- Un jeton d'accès est rafraîchi quand il sert et qu'il va expirer, la connexion étant verrouillée
  pour que deux appels ne le rafraîchissent pas en même temps. Un fournisseur qui répond
  `invalid_grant` fait passer la connexion en `needs_reauth` ; une panne la laisse connectée. (**Construit**)
- Un fournisseur peut refuser un jeton avant son expiration. Le poll, la réaction ou la liste de choix
  qui le découvre rafraîchit le jeton une fois, sous le même verrou, et s'exécute une fois de plus ; un
  appel refusé au même moment prend le nouveau jeton au lieu de rafraîchir encore. La connexion ne passe
  en `needs_reauth` que s'il n'y a pas de refresh token, si le rafraîchissement est refusé, ou si le
  nouveau jeton l'est aussi. Une réaction peut être répétée ici parce que le fournisseur a refusé la
  première requête : rien n'a été fait. `connector` ne retente aucun autre échec. (**Construit**)
- Une connexion perdue garde sa raison et sa date. `revoked` : le fournisseur refuse l'accès, retiré par
  l'utilisateur ou par le fournisseur, qu'aucun ne distingue. `expired` : l'accès est arrivé à son terme
  et le fournisseur n'a pas donné de refresh token. La première perte est gardée jusqu'à ce que
  l'utilisateur se reconnecte. (**Construit**)
- `GET /api/v1/connections` et `GET /api/v1/connections/{connectionId}` disent aussi ce que
  l'utilisateur a autorisé, avec les mots du catalogue, et quels workflows dépendent du service. La
  gateway demande à `workflow` ceux de toute une page en un appel (`ListDependents`, 50 par fournisseur
  avec leur total, d'après la version courante de chaque workflow). Quand `workflow` ne répond pas, les
  connexions sont quand même renvoyées, sans ces deux champs. (**Construit**)
- `DELETE /api/v1/connections/{connectionId}` (#482) met d'abord en pause les workflows qui dépendent du
  service, avec leurs hooks (`PauseDependents`), puis supprime la connexion et ses jetons en une
  transaction, qui attend un rafraîchissement en cours, pour que les derniers jetons soient ceux qui sont
  révoqués. La réponse part à ce moment. Le fournisseur est prié de révoquer l'accès après elle, dans la
  limite de `CONNECTOR_REVOKE_TIMEOUT` (3 s), et `connector` l'attend avant de s'arrêter. Google retire
  tout ce que l'utilisateur a accordé quand on lui donne un seul jeton : un utilisateur qui reconnecte le
  même service attend donc la fin de la révocation, au plus aussi longtemps, avant que l'autorisation
  démarre et avant que son code soit échangé. Si la mise en pause échoue, rien n'est supprimé et la requête peut être renvoyée. Si la révocation échoue, les jetons
  sont supprimés quand même : l'échec est journalisé par son type et n'est pas retenté. Un plantage entre
  la suppression et la révocation laisse la même chose, sans trace dans les logs : le produit n'a plus
  aucun jeton, mais le fournisseur les accepte jusqu'à leur expiration, affiche toujours l'application, et
  Discord garde le webhook. L'utilisateur peut retirer l'accès chez le fournisseur. Un workflow activé
  entre les deux étapes échoue à son prochain poll avec `connection.not_found`. Se reconnecter n'active
  pas les workflows. (**Construit**)
- **Limite avec plusieurs réplicas de `connector`.** Un réplica ne connaît pas les révocations des autres.
  Un utilisateur qui se déconnecte par l'un et se reconnecte par un autre en moins de
  `CONNECTOR_REVOKE_TIMEOUT` peut voir le nouvel accès retiré lui aussi : la connexion passe alors en
  `needs_reauth` à sa première utilisation, et se reconnecter encore une fois la répare. Compose lance un
  seul réplica. Une autorisation qui se termine au moment même de la déconnexion a la même limite.
- Quand `connector` s'arrête, il ne lance plus ni rafraîchissement ni révocation, et attend ceux qui
  tournent, au plus `CONNECTOR_PROVIDER_TIMEOUT` plus 2 s (10 s). Une déconnexion qui arrive alors ne
  supprime rien et répond `503`. Une panique dans ce travail est journalisée sans sa valeur et n'arrête
  pas le processus. (**Construit**)
- `GET /api/v1/services/{serviceId}/options` liste les choix d'un paramètre (#485). `connector` lit au
  plus cinq pages du fournisseur par requête, dans la limite de `CONNECTOR_OPTIONS_TIMEOUT` (4 s), et les
  garde 60 s par connexion, compte, source et parent. Une limite de débit du fournisseur devient un `429`
  avec `Retry-After`. Quand une page du fournisseur échoue après que des choix ont été trouvés, ils sont
  renvoyés avec un curseur qui repart de la page en échec. ([ADR 0015](../adr/0015-provider-manifests.md), **Construit**)
- Un rafraîchissement garde un verrou de ligne, donc une connexion à la base, pendant son appel au
  fournisseur : c'est ce verrou qui évite de perdre un refresh token remplacé, y compris entre
  réplicas. Chaque réplica en lance donc au plus deux à la fois par fournisseur ; les autres attendent en
  mémoire, au plus `CONNECTOR_PROVIDER_TIMEOUT`, puis répondent `provider.unavailable`. Le pool compte
  deux connexions par fournisseur plus quatre : un fournisseur qui ne répond pas ne retarde ni les
  autres ni le reste du service. Un appelant cesse d'attendre à sa propre échéance et reçoit
  `provider.unavailable` ; le rafraîchissement continue sans lui, et `connector` l'attend avant de
  s'arrêter. Une limite de débit de l'endpoint de jetons donne le délai annoncé par le fournisseur, une
  minute sinon. (**Construit**)
- Quand un appel à un fournisseur échoue, `connector` journalise le statut HTTP, ou un type de panne
  (`timeout`, `dns`, `network`, `forbidden address`...), jamais le texte de l'erreur, qui peut citer une
  URL, un jeton ou la réponse. Une erreur qu'aucun handler n'a classée est journalisée avec les secrets
  connus masqués. (**Construit**)
- `connector` garde les sorties d'une réaction sous sa clé d'idempotence pendant
  `CONNECTOR_EXECUTION_RETENTION` (72 h) : un appel répété les renvoie sans joindre le fournisseur, et
  la même clé avec un autre utilisateur ou une autre requête est refusée. Pendant l'appel, un bail
  (`CONNECTOR_EXECUTION_LEASE`, 1 min) retient la clé, pour qu'un plantage ne la bloque pas pour
  toujours. Une réaction est arrêtée après la moitié du bail. Elle n'appelle le fournisseur que s'il
  reste un `CONNECTOR_PROVIDER_TIMEOUT` entier : une requête coupée pourrait avoir son effet sans réponse,
  et être renvoyée sous la même clé. Sinon elle répond `provider.unavailable`, et rien n'a été fait.
  (**Construit**)
- Le curseur que renvoie `Poll` est lié au compte tiers, à l'action et à ses paramètres : quand l'un
  d'eux change, le poll suivant ne pose qu'une nouvelle base. Un lot est plafonné par
  `CONNECTOR_POLL_BATCH_EVENTS` et `CONNECTOR_POLL_BATCH_BYTES` ; un événement qui ne pourrait jamais
  partir (plus gros que le plafond en octets, ou sans identifiant ni date) est écarté avec un
  avertissement. (**Construit**)
- Accès par `pgx` et `sqlc` ; migrations `goose`, avec un `up` et un `down`.
- Un workflow (`workflows`) porte son nom, sa description, son état activé, le numéro de sa version courante et une
  `revision`, augmentée à chaque changement de son hook, pour ordonner ce que `SetHook` envoie à `engine`. Chaque
  enregistrement ajoute une ligne à `workflow_versions` avec le graphe entier en `jsonb`, dans une même
  transaction (**Construit**).
- Une version ne change jamais : un trigger refuse tout `UPDATE` de sa ligne, et le numéro de version
  est unique dans son workflow. Il protège contre le code applicatif ; le rôle `workflow` possède la
  table et pourrait retirer le trigger. Supprimer un workflow supprime toutes ses versions.

## 8. Frontières de sécurité

- Seuls Traefik et la gateway ont vocation à être joignables de l'extérieur. En développement,
  PostgreSQL, Redis, Mailpit et les outils d'observabilité sont liés à `127.0.0.1`. (**Construit**)
- Le rôle d'un service ne peut ni lire ni écrire le schéma d'un autre. (**Construit**)
- Compose répartit les conteneurs en réseaux, et deux conteneurs ne se parlent que s'ils en partagent
  un (**Construit**, vérifié par `deploy/compose/networks.test.sh`) :

  | Réseau | Membres |
  |---|---|
  | `front` | Traefik (`edge` dans un déploiement), client web, `gateway` |
  | `services` | `gateway`, les services internes, et Mailpit en développement |
  | `data` | les services internes, les migrations, PostgreSQL |
  | `cache` | `gateway`, Redis |
  | `observability` | les outils de supervision du profil de développement, qui rejoignent les autres réseaux pour collecter |

  Le proxy, le client web et Redis ne partagent donc aucun réseau avec un service gRPC ni avec
  PostgreSQL. Cela réduit qui peut joindre un service, sans authentifier l'appelant : `gateway` et
  chaque service interne atteignent toujours les méthodes anonymes des autres
  ([ADR 0017](../adr/0017-service-identity-and-webhooks.md)). Le proxy et le client web atteignent
  toujours `gateway`, le trafic sortant n'est pas filtré et rien n'est chiffré. Dans le profil
  d'observabilité, Alloy, Prometheus et GlitchTip sont sur `services`, Prometheus aussi sur
  `front`, Grafana et `postgres-exporter` sur `data`, et `redis-exporter` sur `cache`. La séparation est
  vérifiée sur Docker Engine sous Linux, le moteur d'un déploiement. **OrbStack ne l'applique pas** :
  un autre réseau y est masqué par son nom mais joignable par adresse IP, et un conteneur atteint par
  `host.docker.internal` les ports que le développement publie sur `127.0.0.1` (dont PostgreSQL).
- Traefik lit ses routes dans un fichier et n'accède pas au socket Docker. (**Construit**)
- Un service n'accepte une identité d'utilisateur que du jeton signé par la gateway : un JWT
  (Ed25519) valable 60 secondes, dans les métadonnées gRPC `authorization`. Seule la gateway a la clé
  privée. Un service refuse toute méthode appelée sans lui, sauf celles qu'il déclare anonymes.
  (**Construit**) Les appels faits hors d'une requête d'utilisateur (polling, exécution, hooks)
  nomment l'utilisateur dans la requête elle-même : seuls les réseaux privés les protègent.
- Les appels vers les tiers passent par un seul client HTTP filtré (`platform/egress`), contre la
  falsification de requêtes côté serveur : il ne compose que des adresses publiques, vérifiées sur
  l'adresse résolue au moment de la connexion, ignore les variables de proxy, ne suit pas les
  redirections, et borne la durée d'un échange et la taille d'une réponse, en-têtes et corps. Aucun
  réglage ne lève le contrôle, et le linter interdit le client par défaut de la bibliothèque
  standard ; un client construit à la main relève de la relecture. (**Construit** : le client, utilisé
  par `connector` pour les échanges OAuth, les polls et les réactions.) La télémétrie et les rapports
  d'erreur ne sont pas filtrés : leur destination est réglée par l'opérateur, d'ordinaire sur le
  réseau privé. (**Construit**)
- La gateway limite les tentatives de connexion et d'inscription, avec des compteurs dans Redis
  partagés par ses réplicas et qui expirent avec leur fenêtre (un mot de passe faux donné pour se
  réauthentifier compte comme une connexion échouée) : par défaut 5 connexions échouées par
  adresse e-mail et adresse IP et 20 par adresse IP en 15 minutes, 50 par adresse e-mail toutes
  adresses IP confondues en une heure, 3 inscriptions par adresse e-mail et par adresse IP en une
  heure, 10 confirmations par lien et 20 par adresse IP en 15 minutes. Le second facteur est limité
  aussi : 20 secondes étapes échouées par adresse IP en 15 minutes, 5 défis de connexion non passés
  par adresse e-mail et adresse IP en 15 minutes et 10 par adresse e-mail toutes adresses IP
  confondues en une heure, 5 codes faux par utilisateur et 20 par adresse IP à la confirmation du TOTP
  en 15 minutes ([second facteur](../second-factor.md#limites-dessais)). Deux indicateurs d'une
  attaque : les secondes étapes échouées par compte et les défis ouverts par adresse IP
  ([fiche de preuve](../security/sec-auth.md)). Redis est plafonné à 128 Mo et évince d'abord les compteurs les moins récemment utilisés.
  Au-delà d'une limite, la réponse est `429` avec `Retry-After`, que le compte existe ou non. Chaque
  tentative est journalisée avec son adresse IP et son résultat, sans le mot de passe ni l'adresse
  e-mail. L'adresse du client vient de `X-Forwarded-For`, comptée depuis la droite sur les proxys du
  déploiement (`GATEWAY_TRUSTED_PROXY_HOPS`). (**Construit**)
  Limites connues :
  - tant qu'une adresse n'est pas confirmée, n'importe qui peut l'inscrire de nouveau, ce qui annule
    l'inscription en attente et son lien, et épuiser ses inscriptions de l'heure ;
  - sans Redis, les tentatives passent et une erreur est journalisée ;
  - quelqu'un qui dispose de plusieurs adresses peut remplir la limite d'une adresse e-mail et
    retarder la connexion de son propriétaire jusqu'à la fin de la fenêtre ;
  - qui a le mot de passe peut remplir la limite des défis et retarder la seconde étape du
    propriétaire jusqu'à la fin de la fenêtre ;
  - derrière Cloudflare, l'adresse comptée est une adresse de Cloudflare tant que le proxy de l'hôte
    ne fait pas confiance à ses plages : vérifier `client_ip` dans les journaux après un déploiement,
    et relever les limites par IP dans `env/gateway.env` si besoin ;
  - `AREA_PROXY_HOPS=3` sans ce changement sur l'hôte met tout le monde dans le même compteur ;
  - les adresses IPv6 sont comptées par /64, et un /48 en contient 65 536 ;
  - un autre conteneur du réseau partagé `proxy` peut falsifier `X-Forwarded-For`.
- TLS est confié au proxy de l'hôte, que les labels de `compose.prod.yaml` demandent. (**Construit** :
  la configuration)

## 9. Lancer et observer

**Construit** :

```sh
cp .env.example .env
make dev                                                   # ou : docker compose up --build
curl -i http://localhost:8080/api/health
curl http://localhost:9464/metrics                         # métriques des runs, servies par engine-api
docker compose --profile observability up --build          # ajoute Alloy, Prometheus, Loki, Tempo, Grafana et GlitchTip
make check                                                 # lint, tests, vulnérabilités, code généré
```

Les services écrivent des journaux JSON structurés et peuvent exporter traces, métriques et journaux
avec OpenTelemetry. L'export est désactivé sans configuration
([ADR 0013](../adr/0013-observabilite-otel-grafana-glitchtip.md)).

## 10. Points ouverts

- **Stockage du graphe** : le schéma stocke chaque graphe en `jsonb` dans une version immuable.
  L'[ADR 0025](../adr/0025-workflow-graph-storage.md) le consigne et propose la formulation dont le § 9
  du contrat de code a besoin : le groupe doit la confirmer.
- **Branche de condition vide** : autorisée par les contrôles à l'enregistrement, les deux branches
  comprises, et le moteur termine alors le run en `succeeded` ; l'ADR 0003, qui la propose, reste à
  accepter.
- **`gt` et `lt` sur une valeur non numérique** (ADR 0003) : rien ne les contrôle à l'enregistrement ; à
  l'exécution, l'étape échoue avec `condition.not_a_number`.
- **Valeur manquante à l'exécution** : faire échouer l'étape, ou substituer une chaîne vide (ADR 0003).
- **État final d'une revue sans réponse** (ADR 0003) : choisi sur le nœud, `expired` par défaut, comme le
  propose l'[ADR 0029](../adr/0029-suspended-runs.md) ; le groupe doit le confirmer.
- **Gestion des clés pour le produit final** : la clé vient de l'environnement au MVP ; un service de
  secrets dédié (OpenBao Transit) est envisagé. L'ADR 0007 (stockage des jetons tiers et rotation de
  clé) lui est réservé et n'a pas été écrit ; l'écart et les questions que le groupe doit trancher sont dans
  l'[ADR 0026](../adr/0026-persistence-as-built.md).
- **Prévu, avec un ADR et sans code pour l'instant** : un back-office sur un site séparé
  ([ADR 0018](../adr/0018-back-office-separate-site.md)), la propriété des AREA et les équipes
  ([ADR 0020](../adr/0020-ownership-and-teams.md)), l'accès assisté à un compte
  ([ADR 0021](../adr/0021-assisted-account-access.md)), la bibliothèque AREA UI
  ([ADR 0019](../adr/0019-area-ui-component-library.md), encore Proposée), la connexion OIDC
  ([ADR 0024](../adr/0024-authentication-built-by-the-team.md)), un maillage de services avec Kubernetes
  ([ADR 0022](../adr/0022-service-mesh-istio-with-kubernetes.md)) et les widgets et notifications mobiles
  ([ADR 0023](../adr/0023-mobile-platform-capabilities.md)).
