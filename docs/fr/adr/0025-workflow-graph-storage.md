> **Traduction** de [`adr/0025-workflow-graph-storage.md`](../../en/adr/0025-workflow-graph-storage.md). En cas d'écart, la version anglaise fait foi.

# ADR 0025 : Stockage du graphe des workflows et modèle du moteur tels que construits

- **Statut** : Proposé, à confirmer par le groupe
- **Date** : 2026-12-21
- **Décideurs** : le groupe, à confirmer en séance
- **Jalon** : MVP
- **Remplace** : [ADR 0003](0003-modele-moteur-workflows.md) en partie : son modèle de stockage (décision 1), son registre de types de nœuds (décision 8) et les états de run de la décision 7 qui ne sont pas construits
- **Remplacé par** : -

## Contexte

L'[ADR 0003](0003-modele-moteur-workflows.md) proposait un graphe borné, vérifié à l'enregistrement, stocké dans des
tables `nodes` et `edges`. [`persistence/choix-techno-persistance.md`](../persistence/choix-techno-persistance.md) § 5 allait plus loin : une ligne par nœud, pour que
des index uniques partiels et des clés étrangères imposent un déclencheur, une condition et aucune fusion ; il écartait
« un document JSONB par workflow » parce que la base ne garantirait aucune de ces règles.

Le code fait autrement. Depuis #92 (WFL-1, commit `6d93e96`, PR #152, 2026-12-13) :

- [`workflow_init.sql`](../../../server/internal/workflow/store/migrations/20261213200000_workflow_init.sql)
  crée `workflows` et `workflow_versions`. Chaque sauvegarde ajoute une ligne de version dont la colonne `graph jsonb`
  contient tout le graphe, encodé avec `protojson` à partir du message `Graph` de `area.workflow.v1`
  ([`store.go`](../../../server/internal/workflow/store/store.go)). Un trigger refuse tout `UPDATE` d'une
  version ; une clé étrangère différée exige la version courante de chaque workflow.
- La base ne vérifie rien à l'intérieur de `graph`. Toutes les règles de structure sont du code Go dans
  [`workflow/validation`](../../../server/internal/workflow/validation/), exécuté à la création, à la mise à jour et par `Validate`.
- Le moteur ne lit jamais le schéma `workflow`. Chaque job `engine.step` appelle `GetVersion` en gRPC avec le
  `workflow_version_id` du run, trouve son nœud par son id et suit l'arête de la branche choisie
  ([`step.go`](../../../server/internal/engine/step/step.go)). `run_steps` identifie une étape par `(run_id, node_id)`,
  où `node_id` est l'id choisi par le client dans le graphe. `SetHook` copie l'id du nœud déclencheur et
  ses paramètres dans `engine.hooks`.

Le contrat § 9 autorise `jsonb` « only for node configuration and step outputs ». La colonne du graphe, et
`run_steps.inputs`, n'entrent pas dans cette phrase.

## Pourquoi cette décision mérite un ADR

L'ADR 0003 qualifie son modèle de « décision la plus coûteuse à défaire ». Le dépôt dit aujourd'hui trois choses
différentes (l'ADR 0003, le contrat, le schéma), et [`architecture/README.md`](../architecture/README.md) § 10 liste l'écart comme
ouvert depuis l'ossature du 2026-12-11. Un lecteur doit trouver le modèle tel que construit, et pourquoi.

**Pourquoi le schéma a divergé.** Le dépôt n'en garde pas la raison. La note ajoutée le 2026-12-11
(commit `9381940`) dit seulement que « the planned ticket for the `workflow` schema stores the graph as
`jsonb` in an immutable version. One must be chosen. » Le ticket #92 demande « graph in JSONB, never updated »
avec pour seul contexte le contrat § 18 (« a workflow run always references an immutable workflow version »).
La PR #152 dit « Graph stored as `jsonb`, as the issue asks » et renvoie l'alignement du contrat § 9 et de l'ADR 0003 à
une pull request séparée. Aucun ADR ni aucune entrée du changelog ne compare ce choix avec des tables.
**À confirmer par l'auteur du schéma** : la raison probable est qu'un document contenant tout le graphe fait
d'une version immuable un seul insert et un seul trigger, reprend le message `Graph` déjà échangé en gRPC
et par l'API, et convient à un validateur qui lit de toute façon tout le graphe.

## Options considérées

| Option | Ce qu'elle coûte à ce projet |
|---|---|
| **A. Tables `nodes` et `edges`** (ADR 0003, comparatif de persistance) | L'immuabilité impose de recopier toutes les lignes de nœuds et d'arêtes à chaque sauvegarde, avec un trigger par table. Le validateur charge quand même tout le graphe, qu'il faut alors reconstruire à partir des lignes. Les contraintes ne couvrent qu'une partie des règles (absence de cycle, références et schémas de paramètres restent en Go). Écartée *pour ce projet* parce que le validateur Go est la seule source des règles et qu'il est testé par table ; des contraintes en dupliqueraient une partie. |
| **B. Un document `jsonb` par version immuable** (tel que construit) | Aucune garantie de structure par la base : une ligne écrite hors de l'application peut contenir n'importe quel graphe. La forme stockée suit `protojson`, donc renommer un champ ou une valeur d'enum du proto change les clés stockées. Les requêtes par nœud demandent des expressions de chemin JSON. |
| **C. Hybride** : le document comme en B, plus une table dérivée `version_nodes(version_id, node_id, kind, provider_id, component_id)` écrite dans la même transaction | Requêtes indexées par composant, au prix d'un second chemin d'écriture à tenir synchronisé. Aucune requête n'en a besoin pour l'instant ; elle peut s'ajouter plus tard sans toucher à B. |

## Décision

Option B, telle que construite. Une version de workflow est une ligne immuable qui contient tout le graphe en `jsonb`. Le
validateur Go est le seul garde de la structure. Le moteur ne lit une version que par `GetVersion` et désigne
les nœuds par leur id dans le graphe. Modifier un workflow ajoute une version ; un run garde la version avec laquelle il a démarré.

## Conséquences

- **Contrat § 9** : amendement proposé, non appliqué ici : « `jsonb` n'est autorisé que pour la configuration des nœuds,
  les entrées et sorties d'un nœud (étapes, déclencheur, événements, exécutions) et le graphe d'une version de
  workflow immuable (ADR 0025). Une valeur lue par une contrainte, une jointure ou un filtre fréquent reste dans une colonne. »
- **Requête par nœud** : faite sur les versions courantes, par exemple
  `jsonb_path_exists(graph, '$.nodes[*] ? (@.componentId == $c)', jsonb_build_object('c', 'send_message'))`
  avec une jointure sur `workflows.version`. Il n'y a pas d'index ; un index GIN ou l'option C viendra quand une requête en aura besoin.
- **Changements de format** : changer la forme stockée demande une migration qui réécrit `graph`, ce que le
  trigger des versions interdit. Elle doit désactiver le trigger pendant la migration, ou ajouter des versions à la place.
- **Revenir à l'option A** : une migration qui éclate chaque version en lignes, `GetVersion` et le store
  réécrits, le validateur inchangé. `run_steps.node_id` continue de fonctionner si les ids de nœuds restent tels quels.
- L'[ADR 0020](0020-ownership-and-teams.md) (propriété) ajoute des colonnes de propriétaire à `workflows` et enregistre une nouvelle version lors d'un transfert ; il ne
  change pas la façon dont un graphe est stocké. L'[ADR 0026](0026-persistence-as-built.md) est écrit en même temps que celui-ci.

**L'ADR 0003 reste valable pour** : un déclencheur en tête et au moins une réaction, sans maximum dans le modèle (le validateur refuse plus de 100 nœuds ou 256 Kio, pour protéger le moteur partagé) ; au plus une condition,
dont les arêtes `true` et `false` terminent le workflow ; ni fusion ni cycle ; des vérifications à l'enregistrement qui renvoient `422`
avec la règle et le nœud ; une branche vide autorisée (le run se termine `succeeded`, mais aucune étape `branch_empty` n'est
enregistrée) ; des références `{{ trigger.<key> }}` et `{{ node_<id>.<key> }}` vérifiées à l'enregistrement contre les clés publiées
par un nœud qui s'exécute toujours avant, remplacées par substitution sans évaluation ; une valeur manquante fait échouer
l'étape et le run avec `template.missing_value` ; les opérateurs fermés `equals`, `contains`, `gt`, `lt`,
`exists` ; une étape enregistrée avant que la suivante soit mise en file ; une exécution hors de la requête par une file de travail, qui est
l'[ADR 0010](0010-work-queue-river.md) (River), et non l'ADR 0006.

**Construit autrement** : les nouvelles tentatives. L'ADR 0003 réessaie une étape idempotente un nombre borné de fois, puis envoie le
run dans une dead letter store. Le moteur réessaie une étape dont l'erreur de `connector` est transitoire (`Unavailable`,
`DeadlineExceeded`, `Aborted`, ou une limite de débit du fournisseur), jusqu'à `ENGINE_STEP_MAX_ATTEMPTS` (3) tentatives. La
première attente est `ENGINE_STEP_RETRY_DELAY` (30 s), multipliée par `ENGINE_STEP_RETRY_FACTOR` (2) à chaque fois et plafonnée
par `ENGINE_STEP_RETRY_MAX_DELAY` (10 min) ; un délai plus long demandé par le fournisseur l'emporte (#98). Chaque réaction envoie
la clé `run_id:node_id` à chaque tentative. Quand les tentatives sont épuisées, l'étape et le run sont `failed` avec leur cause.
Les types de nœuds ne sont pas des implémentations Go dans un registre du moteur : ce sont
des manifestes de fournisseurs dans `connector` (ADR 0015), appelés en gRPC (ADR 0011).

**Non construit** : le nœud de revue humaine et les états `suspended`, `rejected` et `expired` (présents dans la
contrainte `CHECK` de `runs`, jamais positionnés par le code) ; la dead letter store et le rejeu d'un run en échec ; l'état final
d'une revue restée sans réponse. Aucun ticket ne les couvre au 2026-12-21 ; #106 (figer la sélection des fonctionnalités pour
le produit final) est l'endroit où le groupe décide si AI-REVIEW et ENG-RETRY sont conservées.

**Mise à jour, 2026-12-27** : la dead letter store (#341) et le rejeu d'un run en échec (#342) sont construits. Voir
les points 16 et 21 de l'[architecture](../architecture/README.md).

**Mise à jour, 2026-12-30** : le nœud de revue et l'état `suspended` sont construits (#345), voir
l'[ADR 0029](0029-suspended-runs.md). `rejected` est positionné depuis #346 ; `expired` ne l'est toujours pas (#347).

## ADR liés

- [ADR 0003](0003-modele-moteur-workflows.md) : modèle du moteur, remplacé en partie par cet ADR
- [ADR 0006](0006-hooks-detection-deduplication.md) : hooks, événements et run créés dans une seule transaction
- [ADR 0010](0010-work-queue-river.md) : la file de travail qui exécute les étapes
- ADR 0011 (microservices gRPC), ADR 0015 (manifestes de fournisseurs), ADR 0020 (propriété), ADR 0026
