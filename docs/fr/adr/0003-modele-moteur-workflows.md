> **Traduction** de [`adr/0003-modele-moteur-workflows.md`](../../en/adr/0003-modele-moteur-workflows.md). En cas d'écart, la version anglaise fait foi.

# ADR 0003 — Modèle du moteur de workflows : graphe borné validé à l'enregistrement

- **Statut** : Proposé — à valider par le groupe ; partiellement remplacé par ADR 0025
- **Date** : 2026-12-01
- **Décideurs** : raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), à confirmer en séance
- **Jalon** : Plan
- **Remplace** : —
- **Remplacé par** : [ADR 0025](0025-workflow-graph-storage.md) en partie

## Pourquoi cette décision mérite un ADR

Le moteur est le cœur du produit. Son modèle fixe à la fois le schéma de persistance, le format
échangé avec le builder web (contrat OpenAPI), la sémantique d'échec et la manière d'ajouter un
nouveau type de nœud. Le changer après le MVP oblige à migrer les workflows déjà enregistrés et
à réécrire le builder : c'est la décision la plus coûteuse à défaire du projet. Elle est aussi
demandée par le sujet (« *the workflow model and failure semantics* » fait partie de la documentation
technique). Les features retenues ENG-RETRY, ENG-ASYNC et AI-REVIEW en dépendent directement (§ 7).

## Contexte (contraintes du sujet, `area-project.pdf` § Workflows et § Data between nodes)

- Trois types de nœuds : un **déclencheur** (l'Action), des **réactions**, au plus **une
  condition** à **deux successeurs**.
- Chaîne normale linéaire. Pas de condition imbriquée. Les branches terminent le workflow et ne se
  rejoignent pas.
- Un workflow sans condition, ou avec une seule réaction, reste valide. Le moteur doit démontrer
  un workflow utile d'au moins 4 réactions, mais le modèle de données **ne doit pas** coder 4
  comme maximum.
- La validité structurelle est vérifiée **à l'enregistrement**.
- Chaque type de nœud déclare les clés qu'il publie. Une référence hors déclaration est refusée à
  l'enregistrement. Une valeur manquante à l'exécution est traitée de façon déterministe. La
  substitution **n'évalue jamais** de code fourni par l'utilisateur.
- Les points que le sujet ne fixe pas (par exemple une branche vide) reviennent au groupe, qui
  doit les documenter et les appliquer partout.

## Options considérées

| Option | Description | Pour | Contre, *pour ce projet* |
|---|---|---|---|
| **A. Liste ordonnée + condition « fourche » terminale** | `nodes[]` ordonnés. Le nœud condition, s'il existe, porte deux sous-listes `then[]` et `else[]` de réactions | Très simple à valider et à exécuter. Le builder « liste d'étapes » s'en déduit directement | Le nombre de types de nœuds est figé dans la structure. Ajouter plus tard un type qui a deux sorties impose de changer le format |
| **B. Graphe orienté générique (nœuds + arêtes) avec règles de validation** | Tables `nodes` et `edges`, et un validateur qui impose : 1 déclencheur, ≤ 1 condition, arbre sans fusion | Même format pour un builder canvas ou liste. Extensible sans migration | Le validateur est plus complexe et doit refuser tout ce que le graphe permet en trop (cycles, fusions) : beaucoup de cas à tester |
| **C. DSL textuel / moteur de règles externe** (expressions évaluées, ou moteur type Temporal / n8n) | Workflows décrits par un langage ou délégués à un moteur existant | Puissance, persistance des exécutions fournie (Temporal) | Évaluer des expressions utilisateur contredit l'exigence « never evaluates user-supplied code ». Un moteur externe ajoute une brique lourde à opérer dans Docker Compose et masque la logique que le sujet nous demande de défendre |

## Décision proposée

**Option B restreinte**, c'est-à-dire un graphe stocké sous forme de nœuds et d'arêtes, mais
validé selon les règles de l'option A :

1. **Structure** : `workflow` → `nodes(id, type, kind ∈ {trigger, reaction, condition}, config)` et
   `edges(from, to, branch ∈ {next, true, false})`. Aucune colonne ni contrainte ne limite le
   nombre de réactions.
2. **Validation à l'enregistrement** (serveur Go, endpoint de sauvegarde, refus `422` avec la
   règle violée et le nœud en cause) : exactement 1 déclencheur, en tête. Au plus 1 condition,
   avec exactement deux arêtes `true` et `false`. Chaque nœud a au plus un prédécesseur (pas de
   fusion). Pas de cycle. Pas de nœud après une condition sur le tronc commun.
3. **Branche vide** : *proposé* = autorisée (une branche sans réaction termine le run avec le
   statut `succeeded` et l'étape `branch_empty`). **À valider par le groupe.**
4. **Références entre nœuds** : syntaxe `{{ trigger.<clé> }}` / `{{ node_<id>.<clé> }}`. Chaque
   type de nœud déclare ses clés de sortie dans le catalogue (le même que `about.json`).
   L'enregistrement refuse : une clé non déclarée, une référence vers un nœud qui n'est pas un
   ancêtre (par exemple l'autre branche). La substitution est une **interpolation de chaîne sans
   évaluation** (pas de `text/template` avec fonctions, pas d'expressions).
5. **Valeur manquante à l'exécution** : *proposé* = l'étape échoue avec `missing_value` (nom de
   la clé), le run passe en `failed`, aucune réaction suivante n'est exécutée. Alternative à
   trancher : substituer une chaîne vide. **À valider par le groupe.**
6. **Exécution** : parcours séquentiel depuis le déclencheur. Chaque étape est persistée
   (`run_steps`) avant de passer à la suivante. La condition compare une valeur publiée à un
   littéral avec des opérateurs fermés (`equals`, `contains`, `gt`, `lt`, `exists`). Pas
   d'expression libre.
7. **États d'un run** (imposés par les features retenues) : `queued` → `running` → `succeeded` |
   `failed` | `rejected` | `expired`, avec deux états intermédiaires :
   - `suspended` : un nœud de revue humaine (AI-REVIEW) arrête le run. Rien de ce qui suit ne
     s'exécute. Le run est persisté et survit au redémarrage. Il reprend à l'approbation avec la valeur
     éventuellement modifiée, transmise par le mécanisme normal de références. Un refus donne
     `rejected`, distinct de `failed`. Sans réponse après le délai configuré, le run passe dans l'état
     terminal configuré (par exemple `expired`) ;
   - `retrying` : une étape en échec transitoire est réessayée un nombre borné de fois avec des délais
     croissants, configurables (ENG-RETRY). Une REAction à effet de bord n'est réessayée que si elle
     est idempotente ou fournit une clé d'idempotence au tiers. Une fois les essais épuisés, le run va
     dans une dead letter store, d'où il peut être inspecté et rejoué.
   L'exécution elle-même se fait hors de la requête, par des workers alimentés par une file de travail
   existante (ENG-ASYNC). Le choix de cette file est l'objet d'un ADR dédié (voir ADR 0006).
8. **Extensibilité** : un type de nœud est une implémentation d'une interface Go (déclaration des
   paramètres et des clés publiées, `Execute(ctx, inputs)`) enregistrée dans un registre. Le
   moteur ne connaît que l'interface.

## Conséquences acceptées

- **Positives** : un seul format pour la base, l'API et le builder. Aucun maximum structurel. La
  validation est testable par table (cas valides et invalides). Ajouter un service ne touche pas
  au moteur.
- **Négatives** : le validateur doit refuser explicitement tout ce que le graphe permet en trop.
  Chaque règle doit avoir son test, ce qui coûte une batterie de tests dès le MVP. Le format
  graphe est plus verbeux qu'une liste pour le builder « liste d'étapes ».
- **Avec l'option A** : le builder et la base seraient plus simples, mais introduire un nœud à
  plusieurs sorties ou autoriser plusieurs conditions plus tard demanderait une migration des
  workflows existants et un nouveau contrat API.
- **Avec l'option C** : le produit afficherait des champs d'expression libres. Il faudrait alors
  un bac à sable d'évaluation, ou une brique Temporal en plus dans Docker Compose (base dédiée,
  workers), et la défense porterait sur un moteur que nous n'avons pas écrit.

## Liens

- Sémantique d'échec détaillée et modèle de persistance : `docs/fr/persistence/choix-techno-persistance.md`
  (proposé), puis documentation technique au MVP.
- Scénarios qualité associés : `docs/fr/plan/scenarios-qualite.md`.
- Points ouverts à trancher : branche vide (§ 3), valeur manquante (§ 5), état terminal d'une revue
  sans réponse (§ 7).
