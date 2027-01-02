> **Traduction** de [`adr/0029-suspended-runs.md`](../../en/adr/0029-suspended-runs.md). En cas d'écart, la version anglaise fait foi.

# ADR 0029 : Runs suspendus : l'attente d'une revue humaine est une ligne, pas une tâche

- **Statut** : Proposé, à confirmer par le groupe
- **Date** : 2026-12-30
- **Décideurs** : jerem (responsable d'AI-REVIEW) ; le groupe doit encore confirmer
- **Jalon** : Final Product (construit : la suspension, #345, la réponse, #346, et l'échéance, #347)
- **Remplace** : - (il précise la décision 7 de l'[ADR 0003](0003-modele-moteur-workflows.md))
- **Remplacé par** : -

## Contexte

Un nœud `review` arrête un run jusqu'à ce que son utilisateur approuve ou refuse une valeur (AI-REVIEW).
L'attente dure d'une minute à 30 jours. Le sujet demande que rien ne s'exécute après le nœud, que le run survive
à un redémarrage du serveur, et qu'une revue sans réponse atteigne un état configuré après son délai.

Le moteur exécute une tâche par étape ([ADR 0010](0010-work-queue-river.md)) : un worker exécute un nœud,
enregistre son résultat et met le suivant en file dans la même transaction. Un worker traite dix tâches à
la fois par défaut (`ENGINE_WORKER_CONCURRENCY`), et une tâche interrompue est livrée de nouveau.

## Alternatives

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **La tâche attend** : le worker garde l'étape jusqu'à la réponse | Rien de nouveau à stocker | Chaque revue occupe une place de worker jusqu'à 30 jours : dix suffisent à bloquer tous les autres runs de ce worker. Un redémarrage interrompt l'attente et livre la tâche de nouveau |
| **Une tâche différée est l'attente** : l'étape suivante est en file pour l'échéance, et une réponse l'avance | La file diffère déjà les nouvelles tentatives | L'état de la revue vit dans les arguments d'une tâche, que seule la file peut lire (ADR 0010) : lister les revues d'un utilisateur ou refuser une seconde réponse demanderait une table de toute façon |
| **Un moteur de workflows** comme Temporal, avec ses signaux | Fait pour les longues attentes | Un second moteur et sa base à côté du nôtre ; l'ADR 0003 l'a déjà écarté pour ce projet |
| **Une ligne est l'attente** : le run est `suspended` et rien n'est en file | Survit à un redémarrage, car ce ne sont que des données ; n'occupe aucun worker ; peut être listée et verrouillée | Autre chose doit agir à l'échéance |

## Décision

**L'attente est une ligne de `engine.reviews`.** Quand un run atteint un nœud de revue, une seule transaction :

1. enregistre l'étape à `running`, avec la valeur à revoir dans ses entrées et sans date de fin ;
2. insère la revue : le run, le nœud et celui qui le suit, l'utilisateur, la valeur, l'échéance, et ce qui se
   passe sans réponse ;
3. passe le run à `suspended`.

Elle ne met rien en file. Le nœud suivant n'a ni tâche ni ligne dans `run_steps` : il ne peut pas s'exécuter.

- **La valeur est enregistrée après le remplacement de ses références.** Ce que l'utilisateur lit est ce que les
  nœuds suivants reçoivent s'il approuve. Une valeur manquante met le run en échec avec
  `template.missing_value`, comme pour une réaction.
- **L'échéance est enregistrée comme une date**, calculée une fois à partir du délai du nœud : un redémarrage ne
  la prolonge pas. Sans réponse, la revue finit `expired` par défaut, ou `rejected` ou `approved`, selon le nœud.
- **L'étape n'a pas de statut `suspended` à elle.** Le run le dit déjà, et les clients montrent une telle étape
  comme en attente. Un nouveau statut d'étape changerait le contrat pour la même information.
- **Une revue fait partie de la trace de son run** : un trigger refuse de la modifier une fois le run terminé. Une
  réponse s'écrit donc avant la fin du run.

**La réponse est une seule transaction, faite par l'API (#346).** Elle verrouille le run, écrit la décision dans la
revue et les sorties dans l'étape, puis met le nœud suivant en file (approbation) ou termine le run en `rejected`
(refus). Le worker a noté le nœud suivant en suspendant le run : une réponse n'a donc besoin ni du service workflow
ni d'un worker. L'alternative était une tâche qui termine l'étape de revue dans le worker, qui a le graphe : la
réponse serait alors acceptée avant que le run avance, et un refus pourrait encore échouer. Le prix : un refus
n'enregistre pas les étapes qu'il saute. `gateway` les déduit, comme pour un graphe qui n'a pas pu être lu.

**Le scheduler applique l'échéance (#347).** À chaque passage (5 secondes par défaut), il liste les revues en attente
dont la date est passée et termine chacune dans sa propre transaction, la même que pour une réponse. Cet ADR
prévoyait d'abord une tâche par revue, planifiée à `expires_at`. Le passage régulier a été préféré :

| | Une tâche planifiée par revue | Un passage du scheduler (choisi) |
|---|---|---|
| Plusieurs échecs | La file abandonne la tâche, et le run reste suspendu pour toujours | Le passage suivant réessaie |
| Revues ouvertes avant ce changement | Il faut ajouter une tâche pour chacune | Trouvées comme les autres |
| Revue qui a déjà sa réponse | Sa tâche reste en file, jusqu'à 30 jours | Il ne reste rien |
| Retard après l'échéance | La file cherche aussi les tâches dues à intervalle régulier | Un passage au plus |
| Coût | Un type de tâche de plus | Une requête indexée par passage |

Plusieurs schedulers peuvent tourner : ils peuvent lister la même revue, et le verrou de son run la laisse à un seul.
Une revue qui ne peut pas être terminée est journalisée et ne bloque pas les autres.

## Conséquences

**Positives**

- Un run suspendu ajoute deux lignes et n'occupe aucun worker, quelle que soit la durée de l'attente.
- Une tâche livrée deux fois trouve l'étape déjà enregistrée et ne change rien : une revue par run et par nœud, ce
  qu'une contrainte d'unicité garantit aussi.
- Deux réponses verrouillent le même run : une seule gagne. L'échéance prend le même verrou.
- Un rejeu réutilise l'approbation : l'utilisateur n'est pas interrogé deux fois pour la même valeur.

**Négatives, acceptées**

- Une revue se termine jusqu'à un passage après son échéance, et plus tard si le scheduler est arrêté. Entre les deux,
  une réponse est refusée : le résultat ne dépend pas de ce moment.
- Sans réponse, `approved` laisse passer une valeur que personne n'a lue. C'est un choix de l'auteur du workflow,
  jamais la valeur par défaut, et `decidedBy: timeout` permet de le distinguer.
- La durée d'un run va de sa création à sa fin : elle comprendra l'attente, et les durées des métriques et de la
  page d'activité grandiront avec les revues.
- La valeur à revoir est une donnée personnelle, gardée dans `reviews` en plus des étapes. Elle est supprimée avec
  son run, avec les mêmes limites (SEC-GDPR, [ADR 0026](0026-persistence-as-built.md)).

## Vérification

- `TestAReviewSuspendsTheRun` ([`review_test.go`](../../../server/internal/engine/step/review_test.go)) : le run est
  `suspended`, le nœud suivant n'a ni étape ni tâche, et une tâche livrée de nouveau ne change rien.
- `TestASuspendedRunSurvivesARestart` ([`review_test.go`](../../../server/internal/e2e/review_test.go)) : avec les
  vrais services, le worker est remplacé pendant qu'un run est suspendu. Le nouveau exécute un autre run, et le
  premier est toujours suspendu avec sa valeur.
- `TestAReviewIsAnsweredAfterARestart` (même fichier) : les réponses arrivent pendant que le worker est arrêté.
  Relancé, il envoie le texte modifié du run approuvé, et rien pour le run refusé.
- `TestOnlyOneOfTwoAnswersWins` ([`decide_test.go`](../../../server/internal/engine/step/decide_test.go)) : une
  approbation et un refus envoyés ensemble, l'un des deux reçoit `ErrReviewDecided`.
- `TestAReviewWithoutAnAnswerExpiresAfterARestart` (bout en bout) : l'échéance passe pendant que le scheduler est
  arrêté, et le run finit `expired` quand il redémarre.
- `TestTheAnswerOrTheDeadlineWins` ([`expire_test.go`](../../../server/internal/engine/step/expire_test.go)) : une
  réponse et deux schedulers en même temps, une seule décision.
- `TestReviewsOfAFinishedRunCannotChange`
  ([`migrations_test.go`](../../../server/internal/engine/store/migrations/migrations_test.go)).

## ADR liés

- [ADR 0003](0003-modele-moteur-workflows.md) : modèle du moteur et états d'un run
- [ADR 0010](0010-work-queue-river.md) : la file qui exécute les étapes
- [ADR 0025](0025-workflow-graph-storage.md) : le moteur tel que construit
