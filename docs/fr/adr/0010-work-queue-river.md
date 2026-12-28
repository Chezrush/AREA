> **Traduction** de [`adr/0010-work-queue-river.md`](../../en/adr/0010-work-queue-river.md). En cas d'écart, la version anglaise fait foi.

# ADR 0010 : File de travail : River

- **Statut** : Accepté
- **Date** : 2026-12-10
- **Décideurs** : le groupe (réunion d'équipe du 2026-12-10) ; à relire par le porteur de ENG-ASYNC
- **Jalon** : MVP
- **Remplace** : partiellement l'[ADR 0011](0011-architecture-microservices-grpc.md) : seulement son choix de « file de travail » (Asynq sur Redis). Le reste de l'ADR 0011 reste en vigueur.
- **Remplacé par** : -
- **Mis à jour** : 2026-12-14, résultat de la vérification (dernière section) ; la décision ne change pas
- **Mis à jour** : 2026-12-28, `identity` a sa propre file (dernière section) ; la décision ne change pas
- **Mis à jour** : 2026-12-21, Redis est désormais utilisé par la gateway ; métriques de run et idempotence de Google (dernière section) ; la décision ne change pas

## Contexte

ENG-ASYNC exige que les workflows s'exécutent via un broker ou une file de jobs existants, avec des
workers séparés de l'API. L'ADR 0006 et l'ADR 0003 ajoutent : la livraison est au moins une fois, chaque
handler est idempotent, et la détection d'un événement, la création de son run et la mise en file de la
première étape ne doivent pas pouvoir se faire à moitié (contrat section 18). Tout le back end est en Go
(ADR 0001).

L'ADR 0011 avait choisi Asynq sur Redis et demandé une comparaison avec River ; cet ADR est cette
comparaison. Asynq ne stocke sa file que dans Redis, donc Redis deviendrait la source de vérité du travail
en attente et aurait besoin d'une persistance durable (AOF) pour qu'on puisse s'y fier. Le contrat de code
garde Redis pour les caches et les compteurs de limitation de débit seulement (section 1.10) : tout ce qui
est perdu avec Redis doit pouvoir être recalculé.

## Alternatives

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **Asynq** (Redis) | Familier (type BullMQ), reprises, tâches planifiées et uniques | La mise en file ne peut pas rejoindre la transaction PostgreSQL qui écrit l'événement et le run : un crash entre les deux perd le travail ou crée un run fantôme, donc une table outbox et un relais deviennent nécessaires. Redis devient une source de vérité, contre la section 1.10 du contrat. Go seulement. v0.x |
| **NATS JetStream** | Mature, léger, tout langage, CNCF | Même trou transactionnel qu'Asynq. Les reprises avec délais croissants, la gestion des lettres mortes et l'unicité sont à construire sur les acquittements. Un composant à état de plus à exploiter |
| **RabbitMQ** | Très mature, tout langage | Le plus lourd à exploiter ; reprises et lettres mortes se configurent avec des exchanges et des TTL ; même trou transactionnel |
| **Une table écrite à la main avec `FOR UPDATE SKIP LOCKED`** | Aucune dépendance | Pas « une file existante » comme le demande ENG-ASYNC ; reprises, planification et unicité seraient toutes à nous |
| **River** (PostgreSQL) | Insertion dans la même transaction que les données métier ; jobs uniques ; reprises avec backoff ; jobs planifiés et périodiques ; les jobs abandonnés servent de liste des jobs en échec ; aucun nouveau composant | API v0.x ; ajoute de la charge sur PostgreSQL ; workers Go seulement |

## Décision

**River, avec le pilote `riverpgxv5`, atteint seulement par l'interface `internal/platform/queue`**
(contrat section 1.7). Le code de l'engine n'importe jamais River. Les jobs vivent dans le schéma `engine`,
détenu par le rôle `engine`. Redis reste un cache et un magasin de compteurs de limitation de débit ; le
perdre ne fait perdre aucun travail.

L'interface expose : la mise en file dans une transaction fournie par l'appelant, une clé d'unicité, un
délai, et l'enregistrement de workers avec une concurrence configurable. Les autres services ne mettent
jamais en file directement.

## Conséquences

**Positives**

- L'événement, le run et son premier job sont écrits dans une seule transaction : tout existe ou rien
  n'existe.
- Aucune infrastructure supplémentaire ; une seule histoire de sauvegarde et de reprise, le même
  PostgreSQL que le reste des données (ADR 0004).
- Redis n'a plus besoin de persistance durable (pas d'exigence AOF) : il contient des caches et des
  compteurs de limitation de débit qui peuvent être reconstruits, et le perdre ne fait perdre aucun travail.
- Le délai de reprise, le nombre de tentatives et l'unicité viennent de la configuration ou de la base de
  données (contrat section 18).

**Négatives, acceptées**

- River est en 0.x : les versions mineures peuvent casser son API, donc la version est épinglée dans
  `go.mod` et mise à jour volontairement. L'interface `platform/queue` limite le rayon d'impact à un seul
  paquet.
- La file ajoute de la charge en lecture et en écriture sur PostgreSQL (polling, notifications, rotation
  des lignes, vacuum). Elle est faible à notre volume mais doit être mesurée (métriques SYS-OBS :
  profondeur de la file, latence des jobs).
- Les workers sont en Go seulement. Un consommateur non Go demanderait un autre ADR (NATS JetStream est le
  candidat probable).
- River apporte ses propres migrations de schéma ; elles doivent être commitées comme migrations goose
  (contrat section 9). Le mécanisme exact est réglé dans FND-4.

## Vérification et limites

Aucune mesure n'est publiée avec cet ADR. Le contrôle d'acceptation est le scénario ENG-ASYNC : mettre du
travail en file, arrêter le worker, le redémarrer, observer que rien n'est perdu et que rien ne s'exécute
deux fois. Il devient un test automatisé dans FND-4, et cet ADR est mis à jour avec le résultat.

À réexaminer si un consommateur non Go apparaît, ou si la charge de la file sur PostgreSQL apparaît dans
les métriques.

## Mise à jour du 2026-12-14 : résultat du contrôle

**Le contrôle annoncé ci-dessus est maintenant un test**, `TestAStoppedWorkerLosesNoWork`
(`server/internal/e2e/worker_test.go`). Il lance `connector`, `workflow` et `engine` sur un vrai
PostgreSQL avec River et de faux fournisseurs, arrête le worker pendant qu'une étape attend sa prochaine
tentative, ouvre de nouvelles issues, puis le redémarre. Il attend que chaque run réussisse, avec un
message et un commentaire par issue. La CI l'exécute avec les tests du serveur ; en local, il demande Go
et Docker :

```sh
cd server && go test -race -count=1 -run TestAStoppedWorkerLosesNoWork ./internal/e2e
```

**Construit** : `internal/platform/queue` (River dans `riverq`, un double en mémoire dans `memq`), les
migrations de River commitées comme fichiers goose, et deux types de jobs, `engine.step` (unique par run,
nœud et tentative) et `engine.poll` (unique par hook). Les workers sont enregistrés via l'implémentation,
pas via l'interface. Il y a deux niveaux de reprise : River rejoue un job après une erreur interne
(`ENGINE_JOB_MAX_ATTEMPTS`), et `engine` met en file une nouvelle tentative après une erreur transitoire
d'un fournisseur (`ENGINE_STEP_MAX_ATTEMPTS`).

**Limites**

- Le test arrête le worker **proprement**. Les jobs d'un worker tué sont récupérés plus tard : voir la mise à
  jour du 2026-12-25.
- La livraison est au moins une fois. Un crash après qu'un fournisseur a accepté une réaction et avant que
  `connector` n'ait stocké le résultat peut la répéter : GitHub, Discord et Spotify déclarent
  `idempotency: none`.
- Un job que River abandonne après sa dernière tentative laisse son run inachevé : rien ne le réconcilie.
- Les métriques de la file (profondeur, latence des jobs) ne sont pas encore exportées, donc la charge sur
  PostgreSQL n'est pas mesurée.
- Aucun service ne se connecte encore à Redis : il tourne dans Compose, pour les caches et compteurs à
  venir.

## Mise à jour du 2026-12-21 : Redis, idempotence et métriques

La décision reste en vigueur : River derrière `internal/platform/queue` (le seul paquet qui l'importe),
Asynq abandonné, et l'événement, le run et son premier job écrits dans une seule transaction
(`ingest.go` enfile avec `EnqueueTx` dans la transaction de `Record`).

- Un service se connecte désormais à Redis : `gateway` y garde ses compteurs de limitation de débit
  (#203, `server/cmd/gateway/main.go`, `server/internal/gateway/ratelimit/redis.go`). Cela remplace la
  dernière limite ci-dessus. Redis ne contient toujours que des compteurs reconstructibles, jamais du
  travail.
- Compose lance toujours Redis avec `--appendonly yes` (`compose.yaml`), pour que les compteurs survivent
  à un redémarrage. C'est une commodité, pas une exigence de la décision.
- Google (#205) déclare `idempotency: native` ; GitHub, Discord et Spotify déclarent toujours `none`.
- Les métriques de la file (profondeur, latence des jobs) ne sont toujours pas exportées. #206 n'ajoute
  que des métriques de run (`area_runs_total`, `area_run_duration_seconds`), voir
  l'[ADR 0013](0013-observabilite-otel-grafana-glitchtip.md).

## Mise à jour du 2026-12-25 : deux files et une récupération plus rapide

- **Les polls et les étapes ne partagent plus leurs workers.** Les polls vont dans la file River `poll`
  (`ENGINE_POLL_CONCURRENCY`), les étapes restent dans la file par défaut (`ENGINE_WORKER_CONCURRENCY`). Un
  fournisseur lent peut occuper les workers des polls, pas ceux des étapes. Les polls mis dans la file par
  défaut par une version antérieure sont toujours traités. Une version antérieure ne lit pas la file
  `poll` : avant d'y revenir, laisser cette file se vider, sinon ses hooks restent muets.
- **Un worker tué fait perdre des minutes, pas une heure.** Le délai maximal d'un job est calculé à partir
  des délais des appels (`Config.queue` dans `server/internal/engine/app/app.go`), 1 min 45 s par défaut, et
  River récupère un job encore « running » une minute plus tard. Une étape s'exécute alors de nouveau ; un
  poll, qui n'a qu'une tentative, est abandonné et le scheduler met le suivant en file.
- **Tests** : `TestAFullQueueDoesNotBlockAnother`, `TestJobsOfAKilledWorkerAreRescued` (riverq, l'arrêt
  brutal est simulé dans la table des jobs), `TestWorkerRunsPollsOfBothQueuesAndSteps` (app).
- **Limites** : les fournisseurs partagent toujours les workers des polls, donc un fournisseur lent retarde
  les polls des autres, et des réactions lentes retardent toujours les autres étapes. Aucune limite ne
  s'applique par utilisateur.

## Mise à jour du 2026-12-28 : la file d'`identity`

`identity` met désormais des jobs en file et les traite : l'e-mail d'un événement d'identité (#675, ADR 0027). Cela
remplace « les autres services ne mettent jamais de job en file » et « les jobs vivent dans le schéma
`engine` » dans la décision. Il a ses propres tables River, dans le schéma `identity` et sous le rôle
`identity` (`server/internal/identity/store/migrations/`), passe toujours par `internal/platform/queue`,
et aucun service ne lit la file d'un autre.
