> **Traduction** de [`plan/selection-features.md`](../../en/plan/selection-features.md). En cas d'écart, la version anglaise fait foi.

# Sélection des fonctionnalités additionnelles

- **Statut** : **Décidée par le groupe** le 2026-12-01 (révisable une seule fois, au MVP)
- **Fiches détaillées** : [`features/fiches-sec.md`](features/fiches-sec.md) (SEC-AUTH, SEC-GDPR) et
  [`features/fiches-sys-ai-eng.md`](features/fiches-sys-ai-eng.md) (AI-PROMPT, SYS-K8S, SYS-OBS).
  **ENG-ASYNC, ENG-RETRY et AI-REVIEW n'ont pas encore de fiche** (tâche à faire, voir la fin).

## Règles (`area-project.pdf`)

M = 4, donc **D ≥ 8**, S ≥ 5 dont au moins la moitié en OAuth2, A + R ≥ 10. Une feature dont un seul
critère n'est pas observable vaut **0**. Au MVP, au moins **1/3 des points** doivent être observables.

## Sélection : 18 points, 4 domaines

| Responsable | Feature | Pts | Domaine | Coût estimé (j-p) |
|---|---|---|---|---|
| raph (gigabyteZ390) | SEC-AUTH Authentication hardening | 2 | SEC | 4-6 (fiche) |
| raph (gigabyteZ390) | SEC-GDPR Personal data compliance | 2 | SEC | 4-5 (fiche) |
| gab | ENG-ASYNC Asynchronous execution | 3 | ENG | 5-8 (*estimation sans fiche*) |
| gab | ENG-RETRY Retries and idempotency | 2 | ENG | 4-6 (*estimation sans fiche*) |
| jerem (R0GW1N) | AI-PROMPT Prompt versioning | 1 | AI | 2-3 (fiche) |
| jerem (R0GW1N) | AI-REVIEW Human validation | 2 | AI | 4-6 (*estimation sans fiche*) |
| val | SYS-K8S Container orchestration | 3 | SYS | 6-9 (fiche) |
| val | SYS-OBS Observability | 3 | SYS | 6-8 (fiche) |
| | **Total** | **18** | SEC 4, ENG 5, AI 3, SYS 6 | **35-51** |

La correspondance entre pseudos GitHub et prénoms n'est établie par l'historique git que pour raph
(gigabyteZ390) et jerem (R0GW1N). Celle de gab et val reste à compléter.

**Contrôles :**
- D = 18 ≥ 8, soit **10 points de marge** : on peut perdre une feature de 3 points et rester très au-dessus.
- 4 domaines, 2 features par membre : chacun est responsable d'un domaine entier.
- **MVP : il faut 6 points observables au 14/12.** Candidates les plus réalistes : ENG-RETRY (2, la
  sémantique d'échec est due par le socle), AI-PROMPT (1, implémentation déterministe), SEC-AUTH (2,
  limitation de débit sur la connexion), et une partie de SYS-OBS (journaux et historique des runs) ou
  d'ENG-ASYNC (worker séparé). **À confirmer par chaque responsable.**

## Dépendances et synergies (vérifiées dans le catalogue)

- **ENG-RETRY ne dépend pas d'ENG-ASYNC** (« *Retries do not require a broker, and this requirement never
  requires ENG-ASYNC* »). Mais les deux touchent l'exécuteur : gab doit les concevoir ensemble (file de
  travail, réessais, dead letter store, idempotence des REActions). Le dernier critère d'ENG-RETRY demande
  d'expliquer comment réessai, persistance et idempotence dépendent les uns des autres.
- **ENG-ASYNC exige « *an existing broker or job queue* »**, ce qui contredit l'option retenue dans l'ADR 0006
  hooks (pas de file externe). Il faut réviser l'ADR 0006. Une file adossée à PostgreSQL (une seule
  brique) ou un broker (Redis, NATS) sont à comparer, choix à justifier.
- **AI-REVIEW** : un run suspendu doit survivre au redémarrage du serveur (persistance des runs, ADR 0004).
  Le **mobile** doit lister les revues en attente (ADR 0002 Expo). Le délai est configurable (fixé à 1 min
  par l'évaluateur). Aucun appel de modèle, **pas besoin d'AI-NODE**.
- **AI-PROMPT** : les instructions vivent dans un artefact versionné hors du code, et une commande compare
  deux versions sur 10 entrées ou plus, **sans modèle**, sur une implémentation déterministe fournie par la
  feature. Pas besoin d'AI-NODE ni d'AI-EVAL. Le nœud qui consomme le prompt est à définir avec jerem.
- **SYS-K8S et SYS-OBS** : 6 points et 12 à 17 j-p sur un seul membre. C'est la charge la plus lourde. Les
  workers d'ENG-ASYNC se prêtent à la mise à l'échelle dans K8S. Les hooks multi-instances exigent le
  `SKIP LOCKED` de l'ADR 0006.
- **SEC-GDPR** : l'export et la suppression doivent couvrir les traces de SYS-OBS et les runs suspendus
  d'AI-REVIEW.

## Risques à assumer devant le jury

1. **Charge déséquilibrée** : val 12-17 j-p, jerem 6-9 j-p. À rééquilibrer par les tâches du socle.
2. **Trois features à 3 points** (ENG-ASYNC, SYS-K8S, SYS-OBS) : il suffit d'un critère manquant pour
   perdre 3 points chacune.
3. **Trois features sans fiche** à ce jour : leurs critères sont repris ci-dessus, mais l'observabilité
   critère par critère reste à écrire.
4. **ENG-ADR, SEC-CRYPTO et SYS-BACKUP ne sont pas retenues** : les ADR et le chiffrement des jetons
   restent dus par le socle (documentation des décisions, secrets jamais exposés), mais ne rapportent pas
   de points.

## Fournisseurs retenus (2026-12-01)

Google, Discord, Spotify, GitHub, Twitch, Microsoft : 6 services en OAuth2, donc S = 6 ≥ 5. A + R ≥ 10
reste à définir sur de vrais besoins (tâche T005). Objectif du groupe : une **bibliothèque de connecteurs**
qui permet d'ajouter vite un fournisseur. Cela recoupe ENG-EXT (2 points, non retenue) : un candidat
naturel si la sélection est révisée au MVP.

## À faire après la soutenance

- Fiches ENG-ASYNC, ENG-RETRY, AI-REVIEW (même format que les autres).
- Réaligner `taches.csv` (lot features) et `questions-architecture.md` sur cette sélection.
- Réviser l'ADR 0006 hooks pour la file de travail d'ENG-ASYNC.
