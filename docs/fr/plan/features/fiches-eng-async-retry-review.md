> **Traduction** de [`plan/features/fiches-eng-async-retry-review.md`](../../../en/plan/features/fiches-eng-async-retry-review.md). En cas d'écart, la version anglaise fait foi.

# Fiches des fonctionnalités retenues : ENG-ASYNC, ENG-RETRY, AI-REVIEW

Document du jalon **Plan** (01/12/2026). Il complète [`fiches-sec.md`](fiches-sec.md) et
[`fiches-sys-ai-eng.md`](fiches-sys-ai-eng.md) pour les trois features retenues qui n'avaient pas de fiche
(sélection : [`../selection-features.md`](../selection-features.md), décidée le 2026-12-01).

- Source : `area-additional_features.pdf` et `area-project.pdf`. Les verbatims et critères d'acceptation sont recopiés **tels quels** (en anglais).
- Tout ce qui n'est pas une citation est une **proposition** de l'équipe : tables, endpoints, commandes, outils, coûts et jalons peuvent changer.
- Jalons : **MVP** = 14/12/2026 (progrès observables sur au moins un tiers des points retenus), **Final** = 17/01/2027 (chaque critère observable).
- Stack : serveur Go (ADR 0001, accepté), client mobile Expo (ADR 0002, accepté). PostgreSQL (ADR 0004), modèle du moteur (ADR 0003) et hooks (ADR 0006) sont **proposés**, pas encore acceptés.
- Coûts en jours-personne (j/p), tests et documentation compris.

---

## ENG-ASYNC : Asynchronous execution (3 points)

**Verbatim client** : « A slow partner must not hold the whole product hostage or lose work. »

**Besoin reformulé (proposition)** : le déclenchement d'un workflow (hook, appel API) ne fait qu'enregistrer
un travail dans une file. Des workers, processus distincts du serveur d'application, prennent ce travail
et exécutent les nœuds. Un Service tiers lent n'occupe qu'un worker, borné par un timeout documenté, et
le travail en attente survit à l'arrêt des workers.

**Critères d'acceptation**

1. Workflow execution continues outside the request that triggered it, which answers before the work is finished.
2. An existing broker or job queue carries pending work, and the choice is justified.
3. A worker separate from the application server can be stopped, work queued, then restarted without losing that work.
4. Third party waits are bounded by documented timeouts.
5. Worker capacity can be changed through configuration rather than source modification.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Endpoint de déclenchement manuel (dans OpenAPI) qui répond `202` avec l'identifiant du run ; le run passe ensuite de « en attente » à « terminé » dans l'historique | MVP |
| 2 | File existante (option à choisir, voir dépendances) ; justification dans un ADR qui révise l'ADR 0006 | MVP (ADR) ; Final |
| 3 | Service `worker` séparé dans Docker Compose : `docker compose stop worker`, déclenchements, `docker compose start worker`, puis tous les runs s'exécutent | Final |
| 4 | Timeout par appel tiers (`context.WithTimeout` côté Go), valeurs documentées dans `doc/` ; démonstration avec un faux Service lent | MVP (mécanisme) ; Final (doc) |
| 5 | Nombre de workers et concurrence par worker en variables d'environnement (documentées dans `.env.example`) ; `docker compose up --scale worker=N` | Final |

**Dépendances et synergies**

- **Critère 2** : « *An existing broker or job queue carries pending work* ». L'ADR 0006 (proposé) écarte
  l'option C « File de messages externe (Redis Streams, NATS) + workers » (« Surdimensionné pour le volume
  visé »). **L'ADR 0006 doit donc être révisé** (nouvel ADR) pour la file de travail. La détection et la
  déduplication des événements (`hook_events`, `ON CONFLICT DO NOTHING`) restent valables.
- **Options à comparer, aucun choix fait** : une job queue adossée à PostgreSQL (par exemple River, pour Go),
  qui n'ajoute pas de brique à opérer ; un broker dédié (Redis, NATS), qui ajoute un conteneur à surveiller
  et sauvegarder. Le critère dit « *existing* » : une file écrite par l'équipe ne convient pas.
- **ENG-RETRY** : indépendant (voir sa fiche), mais les deux touchent l'exécuteur et sont conçus ensemble
  par le même responsable.
- **SYS-K8S** (val) : les workers sont le composant naturel à mettre à l'échelle (Deployment séparé,
  nombre de réplicas en configuration). Les hooks multi-instances reposent sur `SKIP LOCKED` (ADR 0006).
- **SYS-OBS** (val) : chaque run exécuté par un worker écrit son enregistrement dans le même stock ; le
  temps d'attente en file peut être une métrique.
- **AI-REVIEW** (jerem) : un run suspendu ne doit pas occuper un worker ; la reprise après approbation
  remet un travail en file.

**Coût** : 5 à 8 j/p. **Risque : moyen à élevé.** 3 points perdus si un seul critère manque ; révision
d'ADR à mener tôt ; deux processus à déployer (Compose et K8S) ; tests de reprise après arrêt.

**Faisabilité MVP** : partielle (réponse avant la fin du travail, timeouts, ADR de la file). Le worker
séparé arrêté puis redémarré est visé au Final.

**Justification pédagogique** : c'est la réponse directe à l'exigence du socle « un Service tiers lent ne
bloque pas le reste ». Elle oblige à comparer de vraies briques existantes (file sur PostgreSQL contre
broker), ce qui est le rôle d'architecte demandé.

**Responsable** : gab.

---

## ENG-RETRY : Retries and idempotency (2 points)

**Verbatim client** : « Transient errors should recover without performing the same side effect four times. »

**Besoin reformulé (proposition)** : un nœud en échec transitoire est réessayé un nombre borné de fois avec
un délai croissant. Une REAction à effet de bord (envoyer un message, créer une issue) porte une clé
d'idempotence qui empêche de produire deux fois l'effet. Un run épuisé part dans un stock de lettres
mortes, consultable et rejouable.

**Critères d'acceptation**

1. Failed nodes are retried automatically a bounded number of times with growing delays, stated before the evaluator provokes a failure.
2. Retries do not require a broker, and this requirement never requires ENG-ASYNC.
3. A side effecting REAction is protected against duplicate effects during retry, and the mechanism is explained.
4. Exhausted work is retained in a dead letter store from which it can be inspected and replayed.
5. The evaluator removes the cause of failure and replays a dead lettered run successfully.
6. The retry policy, attempts and delays are configuration.
7. The group explains how retry, persistence and idempotence depend on each other in its architecture.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Politique annoncée (par exemple 3 tentatives, backoff exponentiel) ; faux Service qui renvoie `503` ; chaque tentative visible dans les étapes du run (`run_steps`, ADR 0003) | MVP |
| 2 | Réessais pilotés par l'exécuteur et l'état persisté en base, sans broker ; vérifiable en désactivant ENG-ASYNC | MVP |
| 3 | Clé d'idempotence par (run, nœud) transmise au Service quand il l'accepte, sinon enregistrement de l'effet avant de réessayer ; explication dans `doc/` | Final |
| 4 | Table de lettres mortes (run, nœud, dernière erreur, tentatives) ; vue web et endpoint de rejeu dans OpenAPI | Final |
| 5 | Démo : le faux Service redevient sain, l'évaluateur rejoue le run, qui termine en succès | Final |
| 6 | Nombre de tentatives, délai initial, facteur et plafond en variables d'environnement, documentés dans `.env.example` | MVP |
| 7 | Section dédiée dans la doc du modèle de workflow et de la sémantique d'échec | Final |

**Dépendances et synergies**

- **Critère 2** : « *Retries do not require a broker, and this requirement never requires ENG-ASYNC.* »
  ENG-RETRY peut donc être observable au MVP avant la file d'ENG-ASYNC.
- Le socle exige une **sémantique d'échec documentée** : ENG-RETRY la précise (échec transitoire,
  échec définitif, lettre morte). À aligner avec l'ADR 0003 (run en `failed`, étape en `missing_value`).
- **Critère 7** : la persistance de chaque étape (ADR 0003, ADR 0004) rend la reprise possible ;
  l'idempotence rend le réessai sûr. Avec ENG-ASYNC, une file qui relivre un travail a le même besoin
  d'idempotence.
- **SYS-OBS** (val) : les tentatives et les lettres mortes apparaissent dans le stock des runs ; le taux
  d'échec ne doit pas compter deux fois un run rejoué (à préciser).
- **SEC-GDPR** (raph) : les lettres mortes contiennent des entrées de nœuds, donc des données personnelles
  à couvrir par l'export et la suppression.

**Coût** : 4 à 6 j/p. **Risque : moyen.** L'idempotence dépend de chaque Service tiers (tous n'acceptent
pas de clé) ; le rejeu doit éviter de redéclencher des effets déjà produits.

**Faisabilité MVP** : partielle (réessais bornés et configurables sur un faux Service, sans broker).
Lettres mortes, rejeu et explication au Final.

**Justification pédagogique** : elle fait le lien entre persistance, moteur et Services tiers, et
transforme la sémantique d'échec du socle en mécanisme démontrable.

**Responsable** : gab.

---

## AI-REVIEW : Human validation (2 points)

**Verbatim client** : « Your product may draft the answer, but one of my people approves it, and I want to know what happens when nobody does. »

**Besoin reformulé (proposition)** : un type de nœud « revue » suspend le run et enregistre la valeur
produite par le nœud précédent. Un humain l'approuve (éventuellement après l'avoir modifiée), la rejette,
ou ne répond pas : après un délai configurable, le run atteint un état terminal configuré. Le web liste
les revues et permet d'agir ; le mobile les liste seulement.

**Critères d'acceptation**

1. A review node suspends the run, and nothing placed after it executes.
2. A suspended run survives a restart of the application server.
3. The web client lists pending reviews with the value produced before them, and an approval resumes the chain.
4. A value edited before approval is what the following nodes receive through the ordinary key path mechanism.
5. A rejected review ends the run as rejected, distinguishable from failed.
6. An unanswered review reaches the configured terminal state after the configured delay, which the evaluator sets to one minute.
7. The mobile client lists pending reviews, and acting on them is web only.
8. The node makes no model call and is demonstrated on a chain producing a constant value. AI-NODE is not required.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Statut de run « suspendu » en base ; les étapes après le nœud revue restent absentes de `run_steps` | MVP |
| 2 | `docker compose restart server`, puis la revue est toujours listée et approuvable (état en base, ADR 0004, pas en mémoire) | Final |
| 3 | Écran web « Revues en attente » (valeur affichée) ; approbation via un endpoint décrit dans OpenAPI | Final |
| 4 | La valeur modifiée est publiée comme clé déclarée du nœud revue, lue par `{{ node_<id>.<clé> }}` (ADR 0003) | Final |
| 5 | Statut terminal `rejected` distinct de `failed` dans le modèle de run (ADR 0003 à compléter) et dans l'historique | Final |
| 6 | Délai et état terminal en configuration du nœud ; échéance contrôlée par un ordonnanceur côté serveur ; l'évaluateur met 1 min | Final |
| 7 | Écran mobile Expo (ADR 0002) en lecture seule, sans bouton d'action | Final |
| 8 | Démo sur une chaîne déclencheur → valeur constante → revue → REAction ; aucun appel de modèle | Final |

**Dépendances et synergies**

- **Critère 8** : « *AI-NODE is not required.* » Aucun appel de modèle ni fournisseur d'IA.
- **ADR 0004** (persistance) : le run suspendu, la valeur et l'échéance sont en base, sinon le critère 2
  échoue.
- **ADR 0003** (moteur) : ajouter les statuts « suspendu » et `rejected` au modèle de run, distincts de
  `failed`, et la reprise d'un run à partir d'un nœud.
- **ADR 0002** (mobile Expo) : le mobile liste déjà les workflows et leur activité ; la liste des revues
  en attente s'y ajoute, sans action (le mobile ne pilote pas les revues).
- **ENG-ASYNC** (gab) : la reprise après approbation peut passer par la file ; le run suspendu n'occupe pas
  de worker.
- **SYS-OBS** (val) : le run suspendu, approuvé, rejeté ou expiré est tracé dans le même stock de runs.
- **SYS-K8S** (val) : avec plusieurs réplicas, l'échéance des revues ne doit être traitée qu'une fois
  (même mécanisme `SKIP LOCKED` que les hooks, ADR 0006).
- **SEC-GDPR** (raph) : les valeurs en revue sont des données personnelles à couvrir par l'export et la
  suppression.

**Coût** : 4 à 6 j/p. **Risque : moyen.** Touche le moteur (suspension, reprise), le web et le mobile ;
l'expiration doit rester correcte après un redémarrage.

**Faisabilité MVP** : partielle (nœud qui suspend le run, statut persisté). Écrans web et mobile,
expiration et `rejected` au Final.

**Justification pédagogique** : elle oblige à concevoir un état de run long, persistant et reprenable,
et à répartir les rôles entre web (action) et mobile (consultation), comme le demande le socle.

**Responsable** : jerem.

---

## Récapitulatif

| ID | Points | Domaine | Coût (j/p) | Risque | MVP-able | Dépendances / synergies | Responsable |
|---|---|---|---|---|---|---|---|
| ENG-ASYNC | 3 | génie logiciel | 5-8 | moyen à élevé | partiel | file ou broker existant : révision de l'ADR 0006 ; SYS-K8S (workers), SYS-OBS | gab |
| ENG-RETRY | 2 | génie logiciel | 4-6 | moyen | partiel | ni broker ni ENG-ASYNC (critère 2) ; sémantique d'échec du socle ; SYS-OBS, SEC-GDPR | gab |
| AI-REVIEW | 2 | IA | 4-6 | moyen | partiel | pas d'AI-NODE ; ADR 0002, 0003, 0004 ; SYS-OBS, SYS-K8S, SEC-GDPR | jerem |

Rappel du sujet : M = 4, donc D ≥ 8 ; une fonctionnalité ne compte que si **tous** ses critères sont
observables ; la sélection est révisable une seule fois, au MVP.
