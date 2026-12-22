> **Traduction** de [`plan/questions-architecture.md`](../../en/plan/questions-architecture.md). En cas d'écart, la version anglaise fait foi.

# Questions d'architecture : une par membre

- **Statut** : chaque membre présente la sienne en soutenance et peut la reformuler
- **Date** : 2026-12-01
- **Exigence** (`area-project.pdf`, Documentation) : « *At Plan, each member identifies at least one
  significant technical question to investigate or contribute to. By Final, each member must explain
  one architectural decision they materially contributed to.* »

Chaque question découle des features dont le membre est responsable
([`selection-features.md`](selection-features.md)) : l'investigation alimente directement un ADR et
les preuves de la feature. Les tâches correspondantes sont dans [`taches.md`](taches.md).

| Membre | Question | ADR / feature | Échéance de l'investigation |
|---|---|---|---|
| raph (gigabyteZ390) | Comment rester sécurisé sans forcer l'utilisateur à se reconnecter sans arrêt ? | Scénario de compromis TC-01 (pas d'ADR, décision du groupe), SEC-AUTH | Spike avant le 05/12 (chemin critique de l'authentification) |
| gab | Comment ne jamais perdre ni exécuter deux fois un travail quand un worker s'arrête ou qu'un tiers ne répond plus ? | ADR 0006 hooks à réviser + ADR file de travail, ENG-ASYNC, ENG-RETRY | Spike de la file de travail début décembre, avant le moteur |
| jerem (R0GW1N) | Comment suspendre un run pour une durée indéterminée en attendant un humain, sans le perdre au redémarrage ni casser les références entre nœuds ? | ADR 0003 moteur (états de run), AI-REVIEW, AI-PROMPT | Avant le MVP, en même temps que l'exécuteur |
| val (Chezrush) | Comment survivre à la perte d'une instance sans exécuter deux fois un hook, et retrouver après coup ce qui s'est passé ? | ADR 0006 hooks (`SKIP LOCKED`), SYS-K8S, SYS-OBS | Journaux et traces dès le MVP, spike multi-instances après le MVP |

---

## raph : sécurité ou confort de session ?

- **Pourquoi c'est significatif pour AREA** : le compte donne accès, par délégation, aux comptes Google,
  Microsoft, GitHub… de l'utilisateur. Une session volée vaut tous ces accès. Mais un produit qui
  déconnecte toutes les 15 minutes ne sera pas utilisé, surtout sur mobile. Les deux clients stockent la
  session différemment.
- **Options envisagées** :
  1. session serveur opaque (cookie httpOnly sur le web, stockage sécurisé du système sur mobile) ;
  2. JWT d'accès court + refresh token rotatif avec détection de réutilisation ;
  3. JWT longue durée sans refresh (pas de révocation, à démontrer comme inacceptable).
- **Investigation** : spike Go qui implémente 1 et 2. Mesure du délai entre « déconnecter tous les
  appareils » et le refus d'une requête, rejeu d'un cookie volé. Le spike React montre déjà un cookie
  httpOnly sans jeton dans `localStorage` (`docs/fr/web/spikes/react/README.md`).
- **Mesure de succès** : cibles de TC-01 et QS-01 ([`scenarios-qualite.md`](scenarios-qualite.md)).
- **Lien avec SEC-GDPR** : la suppression de compte doit révoquer toutes les sessions.

## gab : ne rien perdre, ne rien faire deux fois

- **Pourquoi c'est significatif** : un workflow AREA enchaîne des appels à des tiers lents ou en panne.
  ENG-ASYNC exige que le travail continue hors de la requête, dans une file existante, et survive à
  l'arrêt d'un worker. ENG-RETRY exige des réessais bornés, sans effet de bord répété, et une dead letter
  store rejouable. Les deux se combinent avec la déduplication des hooks (ADR 0006) : c'est la question
  la plus structurante pour l'exécuteur.
- **Options envisagées** : file adossée à PostgreSQL (une seule brique, transaction commune avec l'état
  du run) ; Redis Streams ; NATS JetStream. Pour l'idempotence : clé d'idempotence fournie au tiers, ou
  réaction déclarée non réessayable.
- **Investigation** : spike qui met en file 100 runs, tue le worker en cours de route, le relance, puis
  compte les runs perdus et les effets en double chez un tiers factice. Mesure du coût opérationnel de
  chaque option dans Docker Compose et dans K8S.
- **Mesure de succès** : 0 run perdu, 0 doublon côté tiers factice (TC-05, QS-02).
- **Conséquence attendue** : révision de l'ADR 0006, qui écartait une file externe avant qu'ENG-ASYNC
  soit retenue.

## jerem : suspendre un run en attendant un humain

- **Pourquoi c'est significatif** : AI-REVIEW place un nœud qui suspend le run jusqu'à une validation.
  Le run doit survivre au redémarrage du serveur, reprendre avec la valeur éventuellement modifiée (par
  le mécanisme normal de références `{{ node_x.key }}`), finir en `rejected` (distinct de `failed`) ou
  atteindre un état terminal après un délai configurable. Cela ajoute un état au moteur (ADR 0003) et
  touche les deux clients (le web agit, le mobile liste). AI-PROMPT pose une question voisine : une
  configuration versionnée hors du code, relue à chaque run.
- **Options envisagées** : run persisté à l'état `suspended` et repris par un événement (la
  validation) ; échéance en base relevée par l'ordonnanceur ; ou attente portée par la file de travail de
  gab (message différé).
- **Investigation** : spike sur une chaîne qui produit une valeur constante (pas d'appel de modèle,
  conforme au critère). Redémarrage du serveur pendant la suspension, délai réglé à 1 minute.
- **Mesure de succès** : le run reprend après le redémarrage, et l'état terminal est atteint à
  1 min ± 10 s.

## val : perdre une instance sans doublon, et voir ce qui s'est passé

- **Pourquoi c'est significatif** : SYS-K8S fait tourner plusieurs instances. Si deux instances prennent
  le même hook, une Action déclenche deux fois ses réactions. SYS-OBS doit permettre de suivre un run à
  travers le serveur, les workers et les tiers, sans journaliser de secrets (TC-03).
- **Options envisagées** : verrouillage des hooks par la base (`SELECT … FOR UPDATE SKIP LOCKED`, ADR
  0006) ; élection d'un leader (bail Kubernetes) ; ordonnanceur séparé à instance unique. Pour
  l'observabilité : journaux structurés avec identifiant de corrélation, métriques, traces.
- **Investigation** : spike avec 2 réplicas sur un cluster local, suppression d'un pod pendant une vague
  de hooks, puis comptage des runs en double et du temps de reprise.
- **Mesure de succès** : 0 doublon et reprise en moins d'une minute (QS-11). Un run en échec se
  retrouve de bout en bout par son identifiant.
