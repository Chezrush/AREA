> **Traduction** de [`adr/0006-hooks-detection-deduplication.md`](../../en/adr/0006-hooks-detection-deduplication.md). En cas d'écart, la version anglaise fait foi.

# ADR 0006 — Hooks : détection, planification et déduplication des événements

- **Statut** : Proposé — à valider par le groupe
- **Date** : 2026-12-01
- **Décideurs** : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), à confirmer en séance
- **Responsable de l'investigation** : Chezrush (`docs/fr/plan/questions-architecture.md`)
- **Remplace** : —
- **Remplacé par** : —
- **Mis à jour** : 2026-12-14, complété par l'[ADR 0010](0010-work-queue-river.md) ; ce qui est construit se trouve dans la dernière section

## Pourquoi cette décision mérite un ADR

Le sujet l'exige explicitement : « *How events are identified, scheduled and persisted is an
architectural decision to document and defend.* » Les hooks déclenchent les workflows sans client
ouvert, et ne doivent jamais traiter la même occurrence comme un nouvel événement. Une erreur ici
produit des réactions en double chez des tiers (mails envoyés deux fois, issues dupliquées), et ces
effets ne s'annulent pas.

## Contexte

- Les services tiers offrent soit une API à interroger (polling), soit des webhooks, soit les deux.
- Le produit tourne en local avec Docker Compose : il n'est pas forcément joignable depuis Internet,
  donc les webhooks entrants ne sont pas toujours utilisables.
- Persistance proposée : PostgreSQL (`docs/fr/persistence/choix-techno-persistance.md`).
- **SYS-K8S est retenue** : plusieurs instances du serveur tourneront en même temps et ne doivent jamais
  prendre le même hook.
- **ENG-ASYNC est retenue** : l'exécution des workflows doit passer par « *an existing broker or job
  queue* » et des workers séparés (voir la révision ci-dessous).
- Une restauration de base fait reculer les curseurs. SYS-BACKUP n'est pas retenue, mais une
  restauration reste possible et son effet doit être connu.

## Alternatives réelles

| Option | Pour | Contre, *pour ce projet* |
|---|---|---|
| **A. Polling planifié dans le serveur Go + curseur par hook + table de déduplication** | Marche partout, y compris en local sans URL publique. Une seule brique (PostgreSQL) | Latence égale à l'intervalle de polling. Consomme les quotas d'API des tiers |
| **B. Webhooks entrants uniquement** | Temps réel, pas de quota consommé | Exige une URL publique (tunnel) pour la démo locale. Tous les services ne les proposent pas. La déduplication reste nécessaire (les tiers réémettent) |
| **C. File de messages externe (Redis Streams, NATS) + workers** | Découplage, reprise sur panne | Une brique de plus à opérer et à sauvegarder. Ne règle pas la déduplication à elle seule. Surdimensionné pour le volume visé |

## Décision proposée

**A par défaut, B en complément pour les services qui le permettent.** Les deux alimentent le **même**
point d'entrée de déduplication.

1. **Identification** : chaque occurrence a une clé `(hook_id, external_event_id)`. L'identifiant
   externe est fourni par le service (id du mail, de l'issue, du fichier). À défaut, c'est un hash
   stable des champs qui identifient l'occurrence, choisi par connecteur et documenté dans son code.
2. **Persistance** : table `hook_events` avec `UNIQUE (hook_id, external_event_id)`. L'insertion se
   fait avec `INSERT … ON CONFLICT DO NOTHING`, et le run n'est créé **que si** la ligne est nouvelle,
   **dans la même transaction** qui avance le curseur du hook.
3. **Planification** : un ordonnanceur dans le serveur prend les hooks dus avec
   `SELECT … FOR UPDATE SKIP LOCKED`. Deux instances ne prennent donc jamais le même hook en même
   temps. L'intervalle est configurable par connecteur, avec un timeout par appel tiers (QS-02).
4. **Restauration** : la table `hook_events` est sauvegardée **avec** les curseurs. Au premier passage
   après une restauration, les événements déjà vus restent refusés par la contrainte d'unicité.
   **Limite assumée** : les événements survenus entre la sauvegarde et la restauration seront traités
   au premier passage. C'est un comportement voulu (ils n'avaient jamais été traités), à documenter.
5. **Rétention** : purge des `hook_events` plus vieux qu'une fenêtre par connecteur (proposé : 30 jours),
   à condition que le curseur du service garantisse qu'ils ne reviendront pas. Valeur **à valider**.

## Révision attendue : la file de travail d'ENG-ASYNC

Cet ADR a été écrit avant que le groupe retienne ENG-ASYNC, et il écarte l'option C (« surdimensionnée »).
ENG-ASYNC change ce constat **pour l'exécution**, pas pour la détection :

- la **détection** reste celle décrite ci-dessus (polling et webhooks, déduplication par contrainte
  d'unicité) ;
- quand une occurrence est nouvelle, le hook **met un run en file** au lieu de l'exécuter lui-même. La
  file est une brique existante, et des workers séparés la consomment (arrêt et relance sans perte,
  capacité réglée par configuration) ;
- le choix de la file (file adossée à PostgreSQL, Redis Streams, NATS JetStream) fera l'objet d'un **ADR
  dédié**, après le spike de gab. Cet ADR-ci sera alors remplacé, ou complété, en le citant.

## Conséquences acceptées

- **Positives** : une seule brique d'infrastructure. Une garantie « au plus une fois par occurrence »
  portée par une contrainte de base, testable par rejeu (QS-04). Compatible avec plusieurs instances.
- **Négatives** : la latence de détection dépend de l'intervalle de polling. Les quotas d'API tiers
  doivent être surveillés. Le hash de repli doit être choisi avec soin pour chaque connecteur.
- **Avec l'option B seule** : la démo exigerait un tunnel public, et un service sans webhook ne
  pourrait pas avoir d'Action.
- **Avec l'option C** : Docker Compose gagnerait un conteneur Redis ou NATS à sauvegarder et à
  surveiller, et la déduplication devrait quand même être écrite côté consommateur.

## Preuves

- Contrainte d'unicité démontrée dans le spike de persistance : `docs/en/persistence/spike/`.
- À faire : rejeu d'un lot d'événements, puis restauration et rejeu (tâches dans `docs/fr/plan/taches.md`).

## Mise à jour du 2026-12-14 : ce qui est construit

Le statut reste proposé : le dépôt n'enregistre aucune acceptation par le groupe.

La révision annoncée ci-dessus est faite : l'[ADR 0010](0010-work-queue-river.md) place la file (River) dans
PostgreSQL. Il complète cet ADR sans changer la façon de détecter les événements, et aucun broker séparé n'a
été ajouté.

**Construit** dans `server/internal/engine` :

- **Identification** : `hook_events` est unique sur `(hook_id, external_id)`, et un événement sans id est
  refusé. L'id est l'id de l'issue GitHub, le titre Spotify et la date du like ou, pour un titre en cours
  de lecture, un compteur conservé dans le curseur. Aucun connecteur ne hache de champs.
- **Une transaction** enregistre un nouvel événement, son run et le premier job d'étape, et avance le curseur
  (`ingest/ingest.go`, `poll/poll.go`). Un curseur déplacé entre-temps par un autre est détecté par
  `cursor_version`, et le polling reprend.
- **Planification** : le processus `engine scheduler` prend les hooks dus avec `FOR UPDATE SKIP LOCKED` et met
  en file un job de polling unique par hook, avec une seule tentative. `engine worker` appelle ensuite
  `connector`, hors de toute transaction et avec un délai limite (`ENGINE_CONNECTOR_TIMEOUT`).
- **Premier polling** : il enregistre seulement où en est la source. Réactiver un workflow, ou changer son
  déclencheur, réinitialise le curseur, donc ce qui s'est passé entre-temps n'est pas rejoué. Le polling
  suivant est alors dû sous 30 secondes, pas avant, pour qu'activer et désactiver un workflow ne puisse
  pas forcer des pollings ; les événements comptent à partir de lui.
- **Tests** : `TestSameEventTwentyTimesConcurrentlyCreatesOneRun` (ingest),
  `TestTwoSchedulersNeverClaimTheSameHook` (scheduler), `TestFirstPollOnlySetsTheBaseline` (poll).

**Non construit, ou différent de la proposition**

- **Un seul intervalle pour tous les hooks** (`ENGINE_POLL_INTERVAL`, une minute). Les manifestes en
  déclarent un par action (10 s pour un titre en cours de lecture) et il est validé, mais `engine` ne
  l'applique pas : un titre qui commence et finit entre deux interrogations est manqué.
- Les **webhooks** (option B) ne sont pas implémentés : voir l'[ADR 0017](0017-service-identity-and-webhooks.md).
- **Aucune purge** de `hook_events`. Les runs y font référence et un run terminé ne peut pas être supprimé,
  donc une purge demande d'abord le rôle de rétention du contrat (section 9).
- **Aucun backoff sur une limite de débit** : une interrogation en échec attend l'intervalle suivant, quel que soit
  le délai demandé par le fournisseur.
- **Restauration** : le rejeu après une restauration n'est pas testé.
- **Arrêt brutal d'un worker pendant un polling** : le job reste « running » et garde la clé d'unicité de son
  hook jusqu'à ce que River le récupère, environ trois minutes plus tard par défaut
  ([ADR 0010](0010-work-queue-river.md)). Ce hook n'est pas interrogé entre-temps.
