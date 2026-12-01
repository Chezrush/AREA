# Découpage en tâches du projet (Plan → Final)

> ⚠️ **À réaligner (2026-12-01, 15h50)** : ce document a été construit sur une sélection de features
> *proposée* (SEC-AUTH, SEC-CRYPTO, SYS-BACKUP, AI-GUARD, ENG-ADR…). Le groupe a depuis **décidé** une autre
> sélection : voir [`selection-features.md`](selection-features.md). Le socle, la doc, la vérification et les
> jalons restent valables. Les tâches et questions liées aux anciennes features sont à remplacer.


- **Statut** : Proposé, à valider par le groupe en revue (tâche T002). La répartition du socle entre membres est une **proposition** : chacun la corrige selon ce qu'il connaît.
- **Date** : 2026-12-01
- **Source importable** : [`taches.csv`](taches.csv) (91 tâches, une ligne = une issue du Project AREA ; dépendances séparées par `;`).
- **Liens** : [`selection-features.md`](selection-features.md) (responsables des features), [`questions-architecture.md`](questions-architecture.md), [`methode-et-outils.md`](methode-et-outils.md) (Kanban, WIP ≤ 2 par personne), fiches [`features/`](features/), [ADR 0003](../adr/0002-modele-moteur-workflows.md).

## 1. Résumé

| | |
|---|---|
| Tâches | 91 (Plan 4, MVP 42, Final 45) |
| Charge estimée | 86 j-p, soit 21,25 à 21,75 j-p par membre |
| Chemin critique MVP | 13 tâches, du 01/12 au 15/12, porté surtout par le moteur de workflows (R0GW1N) |
| Marge MVP | **1 jour** (fin du test de bout en bout le 13/12, démo le 15/12, le 14/12 sert à la préparer) |
| Points observables au MVP | SYS-HEALTH, SEC-DEPS, SYS-SECRETS, SYS-BACKUP, ENG-ADR = 6 points, plus SEC-CRYPTO (partiel) et AI-GUARD (partiel). Minimum : 12 / 3 = 4 |

Chaque tâche a un verbe et un résultat vérifiable, un responsable, des dates, une estimation et ses dépendances. Les tests unitaires, la mise à jour de l'OpenAPI et de la doc font partie de chaque tâche (définition de « fini », `methode-et-outils.md`) : ils ne sont pas dupliqués en tâches séparées, sauf les tests transverses (conformité OpenAPI, tests fonctionnels, audits).

## 2. Hypothèses (à confirmer)

1. **Date de démo MVP : 15/12/2026** (semaine du 14/12, date exacte sur My non vérifiée).
2. **Vacances de Noël : 19/12 → 04/01**, à confirmer. Capacité **réduite, pas nulle** : 1,5 à 3,5 j-p par membre, sur des tâches petites et indépendantes (services 3 à 5, écran mobile, corpus AI-GUARD). Aucune tâche du chemin critique n'y est placée.
3. **Capacité** : environ 10 j-p par membre entre le 02/12 et le 15/12 (jours calendaires, week-ends compris). C'est **chargé** : 10,25 à 11,25 j-p planifiés par membre sur cette période. Si la revue hebdomadaire du 07/12 montre un retard, on coupe dans la liste de la section 4 plutôt que de décaler la démo.
4. Dates en jours calendaires ; une tâche peut commencer le jour où sa dépendance se termine (passage de relais dans la journée).
5. **Gel des features au MVP** : la sélection peut être révisée une seule fois, en T044 ; après le 15/12, les tâches Final ne font que compléter les critères des 8 features retenues.
6. **Mobile** : le groupe a livré le comparatif et l'ADR 0002 (Expo, Proposé) le 01/12 (`doc/mobile/`, PR #11). Restent la relecture, la preuve APK en conteneur et l'acceptation (T008 → T009 → T010, du 02/12 au 07/12) ; le client mobile se construit après le MVP, qui ne l'exige pas.
7. **Services** : pas encore choisis. T005 les choisit sur de vrais besoins (≥ 5 services, ≥ 3 en OAuth2, A + R ≥ 10). Le MVP n'en implémente que deux (T028, T029), les trois autres sont au Final (T049 à T051).
8. **Avancements par rapport à `questions-architecture.md`** : les spikes hooks (T023) et session (T025) sont avancés aux 05/12 et 03/12 au lieu des 09/12 et 11/12, parce que les hooks et l'authentification sont sur le chemin critique. À valider par leurs responsables.
9. Nom du 4e membre inconnu : « Membre D ».

## 3. Charge par membre et par jalon (j-p)

| Membre | Plan | MVP | Final | **Total** |
|---|---|---|---|---|
| gigabyteZ390 | 0,5 | 9,75 | 11,25 | **21,5** |
| Chezrush | 0,75 | 9,75 | 10,75 | **21,25** |
| R0GW1N | 0,5 | 10,75 | 10,5 | **21,75** |
| Membre D | 0 | 10,25 | 11,25 | **21,5** |
| **Équipe** | 1,75 | 40,5 | 43,75 | **86** |

Répartition dans le temps (j-p planifiés, répartis uniformément sur la durée de chaque tâche) :

| Membre | 01-15/12 | 16-18/12 | Vacances 19/12-04/01 | 05-17/01 |
|---|---|---|---|---|
| gigabyteZ390 | 10,25 | 1,6 | 3,4 | 6,25 |
| Chezrush | 10,5 | 2 | 1,5 | 7,25 |
| R0GW1N | 11,25 | 1,75 | 1,5 | 7,25 |
| Membre D | 10,25 | 1,5 | 3 | 6,75 |

**Logique de la répartition du socle (proposée)**, alignée sur les questions d'architecture et les features de chacun :

- **gigabyteZ390** : stratégie de session (T025, sans ADR), comptes, confirmation par mail, OIDC, client web et builder, SEC-AUTH, SYS-HEALTH, audit a11y web.
- **Chezrush** : squelette Go + Docker Compose, PostgreSQL + migrations, CI, hooks et déduplication (ADR 0006), déploiement automatique (ADR 0008), SYS-BACKUP, SEC-DEPS, README, présentation.
- **R0GW1N** : persistance (ADR 0004), stockage des jetons (ADR 0007), catalogue et `about.json`, moteur (validation, substitution, exécuteur), SEC-CRYPTO, ENG-ADR, HOWTOCONTRIBUTE.
- **Membre D** : relecture de l'ADR 0002 mobile (Expo) et preuve APK, client Android et APK, OpenAPI et test de conformité, OAuth2 des services, SYS-SECRETS, AI-GUARD (ADR 0009), audit a11y mobile, post-mortem.

Deux tâches sortent du responsable de la feature, pour l'équilibre et la cohérence technique : T065 (SEC-AUTH sur la connexion mobile, faite par Membre D qui construit le mobile) et T072 (ADR CI/CD, par Chezrush qui gère la CI).

## 4. Chemin critique jusqu'au MVP

Chaîne qui fixe la date (chaque tâche attend la précédente) :

| # | ID | Tâche | Resp. | Dates |
|---|---|---|---|---|
| 1 | T001 | Présenter le plan | Chezrush | 01/12 |
| 2 | T002 | Valider sélection, responsables et découpage | gigabyteZ390 | 02/12 |
| 3 | T011 | Squelette serveur Go + Docker Compose | Chezrush | 02-03/12 |
| 4 | T013 | PostgreSQL + migrations | Chezrush | 04/12 |
| 5 | T017 | Abstraction Service/Action/REAction + registre | R0GW1N | 05/12 |
| 6 | T019 | `GET /about.json` schéma v1 | R0GW1N | 06/12 |
| 7 | T020 | Modèle de workflow + validation à l'enregistrement | R0GW1N | 07-08/12 |
| 8 | T021 | Substitution `{{ }}` | R0GW1N | 09/12 |
| 9 | T022 | Exécuteur, historique, délais | R0GW1N | 10-11/12 |
| 10 | T030 | Hook → moteur | Chezrush | 12/12 |
| 11 | T041 | Workflow de bout en bout (1 déclencheur + condition + 2 réactions) testé en CI | R0GW1N | 13/12 |
| 12 | T045 | Préparer la démo, verif-jalon, enregistrement de secours, tag v0.2.0 | R0GW1N | 14/12 |
| 13 | T046 | **Démo MVP** | Chezrush | **15/12** |

**Branches qui convergent avec 0 à 1 jour de marge** (marquées `critique = oui` dans le CSV) :

- authentification et accès délégué : T025 session (03-04/12) → T026 comptes (05-07/12) → T027 OAuth2 + jetons chiffrés (08-09/12) → T028 service n°1 (10-11/12) → T030 ;
- hooks : T023 spike dédup (05-07/12) → T024 hooks (08-10/12) → T030 ;
- builder : T033 builder web minimal (10-12/12) → T041 ; service n°2 : T029 (12/12) → T041 ;
- choix des services : T005 (02-03/12) → T017.

**Marge : 1 jour.** R0GW1N porte 8 des 13 tâches de la chaîne : c'est le premier risque du MVP. Parades prévues :

- T020 à T022 suivent l'ADR 0003 déjà rédigé, donc pas de temps de conception à ajouter ;
- si T022 glisse, on coupe d'abord (dans cet ordre) : AI-GUARD au MVP (T040), SEC-CRYPTO au MVP (T038), confirmation visuelle du builder (le workflow peut être enregistré via l'API documentée, puis montré dans le web) ; les 6 points observables restent atteignables sans ces tâches ;
- point d'arrêt : revue du **07/12** (T020 démarré ? T026 fini ?) et du **11/12** (T022 et T024 finis ?).

## 5. Vue d'ensemble (lots et jalons)

```mermaid
gantt
    title AREA : lots et jalons (hypothèses : MVP 15/12, vacances 19/12-04/01)
    dateFormat YYYY-MM-DD
    axisFormat %d/%m
    section Jalons
    Plan                         :milestone, m1, 2026-12-01, 0d
    Démo MVP (gel des features)  :milestone, m2, 2026-12-15, 0d
    Rendu final                  :milestone, m3, 2027-01-17, 0d
    Soutenance                   :crit, 2027-01-18, 3d
    section Décisions
    Services, ADR, spikes session/hooks/mobile :2026-12-02, 6d
    section Socle serveur
    Squelette, base, catalogue, auth, OAuth2   :crit, 2026-12-02, 8d
    Moteur, hooks, services 1-2                :crit, 2026-12-07, 7d
    Comptes (mail, OIDC), services 3-5         :2026-12-16, 20d
    section Web
    Pages, catalogue, builder minimal          :2026-12-04, 9d
    Builder complet, historique, tests         :2027-01-05, 5d
    section Mobile
    Comparatif, spike, ADR                     :2026-12-02, 6d
    Client Android, APK                        :2026-12-16, 22d
    section Features
    Observables au MVP                         :2026-12-05, 10d
    Critères restants                          :2026-12-19, 24d
    section Doc et vérification
    CI, OpenAPI, test de conformité            :2026-12-03, 10d
    Préparation MVP                            :crit, 2026-12-14, 1d
    Audits a11y, doc, fiches SEC               :2027-01-09, 6d
    Post-mortem, démo de secours, présentation :2027-01-14, 4d
```

## 6. Couverture des exigences

| Exigence du sujet | Tâches |
|---|---|
| Socle : comptes, confirmation, auth locale, OIDC | T025, T026, T031, T047, T048 |
| Accès délégué, jetons chiffrés, cycle de vie | T015, T016, T027, T052 |
| Catalogue + `about.json` versionné | T017, T019, T032 |
| Moteur, validation, substitution, ≥ 4 réactions | T020, T021, T022, T041, T053 |
| Hooks + déduplication (ADR) | T023, T024, T030 |
| ≥ 5 services (≥ 3 OAuth2), A + R ≥ 10 | T005, T028, T029, T049, T050, T051 |
| Builder web, client web | T014, T031-T033, T054, T055 |
| Client mobile, URL configurable, APK via Compose | T008-T010, T057-T061 |
| OpenAPI servie + test de conformité | T018, T042 |
| i18n et WCAG AA des deux clients, rapport d'audit | T014, T057, T074-T077 |
| 8 features retenues | SEC-AUTH T062-T065 ; SYS-HEALTH T034 ; SEC-CRYPTO T016, T038, T066 ; ENG-ADR T039, T072, T089 ; SYS-BACKUP T037, T067 ; SEC-DEPS T035, T061, T068 ; AI-GUARD T040, T070, T071 ; SYS-SECRETS T036, T069 |
| ADR | 0003 moteur (rédigé), 0004 persistance T006, 0005 web T007, 0006 hooks T023, 0002 mobile T008-T010, 0007 jetons T015, 0008 CI/CD T072, 0009 frontière de confiance T071 |
| Documentation | T043, T052, T078-T084 |
| Vérification (CI dès la semaine 1, tests, déploiement auto) | T012, T041, T042, T053, T056, T061, T073, T085 |
| Jalons (démo, plan mis à jour, secours, post-mortem, présentation) | T044-T046, T086-T091 |

## 7. Tâches Plan et MVP

| ID | Tâche | Resp. | j-p | Début | Fin | Dépend de | Crit. |
|---|---|---|---|---|---|---|---|
| T001 | Présenter le plan en soutenance et consigner les retours dans une issue | Chezrush | 0,5 | 01/12 | 01/12 | — | **oui** |
| T002 | Valider en revue sélection des 12 points, responsables, questions d'architecture et ce découpage | gigabyteZ390 | 0,5 | 02/12 | 02/12 | T001 | **oui** |
| T003 | Mettre à jour CLAUDE.md (M=4, membres, stack, features, prochain jalon MVP) | Chezrush | 0,25 | 02/12 | 02/12 | T002 |  |
| T004 | Créer les issues du découpage dans le Project AREA avec milestones Plan/MVP/Final | R0GW1N | 0,5 | 03/12 | 03/12 | T002 |  |
| T005 | Définir les Actions/REActions des 6 services retenus (Google, Discord, Spotify, GitHub, Twitch, Microsoft) sur de vrais besoins | gigabyteZ390 | 1 | 02/12 | 03/12 | T002 | **oui** |
| T006 | Accepter l'ADR 0004 persistance PostgreSQL après relecture croisée | R0GW1N | 0,5 | 02/12 | 02/12 | T002 |  |
| T007 | Accepter l'ADR 0005 client web React + Vite après relecture croisée | gigabyteZ390 | 0,25 | 02/12 | 02/12 | T002 |  |
| T008 | Relire en croisé le comparatif mobile du groupe et l'ADR 0002 (Expo, Proposé) | Membre D | 1 | 02/12 | 03/12 | T002 |  |
| T009 | Prouver sur le PoC Expo : liste depuis l'API, URL serveur configurable, TalkBack, APK construit en conteneur | Membre D | 1,5 | 04/12 | 06/12 | T008 |  |
| T010 | Passer l'ADR 0002 client mobile à Accepté (ou le remplacer) selon la preuve T009 | Membre D | 0,5 | 07/12 | 07/12 | T009 |  |
| T011 | Créer le squelette serveur Go (config par env, logs structurés sans secrets) lancé par docker compose up | Chezrush | 1 | 02/12 | 03/12 | T002 | **oui** |
| T012 | Mettre en place la CI GitHub Actions lint + test + build sur chaque PR | Chezrush | 0,75 | 03/12 | 03/12 | T011 |  |
| T013 | Ajouter PostgreSQL à Compose avec migrations versionnées et schéma initial | Chezrush | 1 | 04/12 | 04/12 | T011, T006 | **oui** |
| T014 | Initialiser le client web React + Vite + TS avec i18n FR/EN et lint, servi par Compose | gigabyteZ390 | 0,75 | 04/12 | 04/12 | T007, T012 |  |
| T015 | Rédiger l'ADR 0007 stockage des jetons (chiffrement authentifié, key_id, rotation) | R0GW1N | 0,5 | 03/12 | 03/12 | T006 |  |
| T016 | Implémenter le module de chiffrement authentifié des jetons ; refus de démarrer sans AREA_TOKEN_KEY | R0GW1N | 1 | 04/12 | 05/12 | T015, T011 |  |
| T017 | Définir l'abstraction Service/Action/REAction et le registre déclaré par le serveur | R0GW1N | 0,75 | 05/12 | 05/12 | T013, T005 | **oui** |
| T018 | Écrire la description OpenAPI initiale et la servir avec Swagger UI | Membre D | 0,75 | 04/12 | 05/12 | T011 |  |
| T019 | Exposer GET /about.json conforme au schéma v1, généré depuis le registre et testé | R0GW1N | 0,5 | 06/12 | 06/12 | T017, T018 | **oui** |
| T020 | Implémenter le modèle de workflow et la validation structurelle à l'enregistrement (CRUD /workflows) | R0GW1N | 2 | 07/12 | 08/12 | T019, T013 | **oui** |
| T021 | Implémenter la substitution {{ }} : clés déclarées, refus hors déclaration, valeur manquante déterministe | R0GW1N | 1 | 09/12 | 09/12 | T020 | **oui** |
| T022 | Implémenter l'exécuteur (chaîne linéaire + condition), historique des runs et délais par service | R0GW1N | 1,5 | 10/12 | 11/12 | T021 | **oui** |
| T023 | Valider l'ADR 0006 hooks par un spike de déduplication (occurrence rejouée, restauration) | Chezrush | 1 | 05/12 | 07/12 | T013 | **oui** |
| T024 | Implémenter les hooks (polling planifié + webhooks) avec déduplication par clé d'occurrence persistée | Chezrush | 2 | 08/12 | 10/12 | T023, T017 | **oui** |
| T025 | Choisir la stratégie de session (session opaque ou JWT + refresh rotatif) par un spike mesurant la révocation | gigabyteZ390 | 0,75 | 03/12 | 04/12 | T002 | **oui** |
| T026 | Implémenter inscription, connexion locale et session conformes à la stratégie retenue en T025 | gigabyteZ390 | 1,5 | 05/12 | 07/12 | T025, T013, T018 | **oui** |
| T027 | Implémenter le flux OAuth2 de connexion d'un service et le stockage chiffré des jetons (avec refresh) | Membre D | 1,5 | 08/12 | 09/12 | T026, T016, T017 | **oui** |
| T028 | Implémenter le service n°1 (OAuth2) : une Action déclencheur et une REAction | Membre D | 1 | 10/12 | 11/12 | T027, T024 | **oui** |
| T029 | Implémenter le service n°2 (OAuth2) : deux REActions | Membre D | 1 | 12/12 | 12/12 | T027 | **oui** |
| T030 | Brancher les hooks sur le moteur : un événement lance le workflow sans client ouvert | Chezrush | 0,5 | 12/12 | 12/12 | T024, T022, T028 | **oui** |
| T031 | Construire les pages web inscription, connexion et déconnexion (i18n, erreurs liées au champ) | gigabyteZ390 | 1 | 08/12 | 08/12 | T026, T014 |  |
| T032 | Construire les pages web catalogue (depuis /about.json) et connexion des services | gigabyteZ390 | 0,75 | 09/12 | 09/12 | T019, T031 |  |
| T033 | Construire le builder web minimal : déclencheur, condition, réactions, mapping des clés | gigabyteZ390 | 2 | 10/12 | 12/12 | T020, T021, T032 | **oui** |
| T034 | SYS-HEALTH : exposer GET /health par dépendance, borné à 1 s, 503 si requise en échec, sans secret | gigabyteZ390 | 1 | 13/12 | 13/12 | T024, T027 |  |
| T035 | SEC-DEPS : scanner les dépendances serveur + web en CI avec seuil bloquant et scan hebdomadaire | Chezrush | 1 | 05/12 | 06/12 | T012 |  |
| T036 | SYS-SECRETS : ajouter gitleaks (historique) en CI et compléter .env.example | Membre D | 0,75 | 06/12 | 07/12 | T012 |  |
| T037 | SYS-BACKUP : service de sauvegarde planifiée hors conteneur DB et scripts/restore.sh | Chezrush | 1,5 | 09/12 | 11/12 | T013 |  |
| T038 | SEC-CRYPTO : dump avant chiffrement, chiffré lisible en base, test d'altération d'un octet | R0GW1N | 0,75 | 12/12 | 12/12 | T027, T016 |  |
| T039 | ENG-ADR : gabarit commun, en-têtes Statut/Date sur tous les ADR, relecture croisée | R0GW1N | 0,5 | 12/12 | 12/12 | T010, T023, T025 |  |
| T040 | AI-GUARD : fournisseur « echo » configurable, liste fixe des catégories PII, corpus de 5 à 10 payloads | Membre D | 1,5 | 13/12 | 14/12 | T022 |  |
| T041 | Démontrer un workflow 1 déclencheur + condition + 2 réactions de bout en bout, couvert par un test fonctionnel en CI | R0GW1N | 1 | 13/12 | 13/12 | T030, T033, T029 | **oui** |
| T042 | Compléter l'OpenAPI des endpoints MVP et ajouter le test de conformité en CI | Membre D | 0,75 | 11/12 | 12/12 | T018, T026, T020 |  |
| T043 | Rédiger la première doc technique (README install/lancement, modèle de workflow, persistance) | gigabyteZ390 | 0,75 | 14/12 | 14/12 | T041 |  |
| T044 | Mettre à jour le plan et rédiger l'analyse des changements (+ décision de révision de la sélection) | Chezrush | 0,75 | 14/12 | 14/12 | T041 |  |
| T045 | Préparer la démo MVP : passer verif-jalon, script de démo, enregistrement de secours, tag v0.2.0 | R0GW1N | 0,75 | 14/12 | 14/12 | T041, T042, T034, T035, T036, T037, T038, T039 | **oui** |
| T046 | Soutenir le jalon MVP (démo en direct) | Chezrush | 0,25 | 15/12 | 15/12 | T043, T044, T045 | **oui** |

## 8. Tâches Final

| ID | Tâche | Resp. | j-p | Début | Fin | Dépend de | Crit. |
|---|---|---|---|---|---|---|---|
| T047 | Implémenter la confirmation de compte par mail (jeton à usage unique, expiration, SMTP de dev dans Compose) | gigabyteZ390 | 1 | 16/12 | 17/12 | T046 |  |
| T048 | Implémenter la connexion OIDC et le lien identité externe ↔ compte local documenté | gigabyteZ390 | 1,5 | 17/12 | 21/12 | T047 |  |
| T049 | Implémenter le service n°3 (OAuth2) : deux composants | gigabyteZ390 | 1,5 | 22/12 | 04/01 | T046 |  |
| T050 | Implémenter le service n°4 : deux composants | R0GW1N | 1,5 | 19/12 | 04/01 | T046 |  |
| T051 | Implémenter le service n°5 : deux composants | Chezrush | 1,5 | 19/12 | 04/01 | T046 |  |
| T052 | Documenter et tester le cycle de vie des jetons délégués (refresh, révocation, expiration) | R0GW1N | 0,75 | 16/12 | 17/12 | T046 |  |
| T053 | Démontrer un workflow utile à 4 réactions ou plus, couvert par un test fonctionnel | R0GW1N | 1 | 05/01 | 06/01 | T050, T049, T051 |  |
| T054 | Compléter le builder web : mapping des données guidé, condition à deux branches, nombre libre de réactions | gigabyteZ390 | 2 | 05/01 | 07/01 | T046 |  |
| T055 | Construire les écrans web liste, activation et historique des workflows | R0GW1N | 1 | 16/12 | 18/12 | T046 |  |
| T056 | Ajouter les tests fonctionnels du parcours principal web (inscription → création d'un AREA) | R0GW1N | 1 | 08/01 | 09/01 | T054, T047 |  |
| T057 | Créer le squelette Android avec URL du serveur configurable, i18n FR/EN et connexion | Membre D | 1,5 | 16/12 | 18/12 | T010, T046 |  |
| T058 | Construire l'écran mobile liste des workflows avec activation/désactivation | Membre D | 1,5 | 19/12 | 04/01 | T057 |  |
| T059 | Construire l'écran mobile historique des exécutions | Membre D | 1 | 05/01 | 06/01 | T058, T055 |  |
| T060 | Produire l'APK installable via Docker Compose et l'exposer au client web | Chezrush | 1 | 05/01 | 06/01 | T057 |  |
| T061 | Ajouter lint, tests et build mobile à la CI (+ scan de dépendances mobile) | Chezrush | 0,5 | 07/01 | 07/01 | T060, T035 |  |
| T062 | SEC-AUTH : allowlist exacte des redirections et refus d'un callback rejoué | gigabyteZ390 | 1 | 22/12 | 04/01 | T048 |  |
| T063 | SEC-AUTH : limitation de débit inscription/connexion, 429 + Retry-After, sans verrouillage définitif | gigabyteZ390 | 1 | 05/01 | 06/01 | T026 |  |
| T064 | SEC-AUTH : PKCE web et journalisation des tentatives limitées sans mot de passe | gigabyteZ390 | 1 | 08/01 | 09/01 | T062, T063 |  |
| T065 | SEC-AUTH : démontrer les mêmes protections sur la connexion mobile (PKCE, redirection) | Membre D | 1 | 10/01 | 11/01 | T064, T057 |  |
| T066 | SEC-CRYPTO : test d'absence de jeton dans les logs d'un run et rotation de clé (commande de re-chiffrement) | R0GW1N | 1,5 | 07/01 | 08/01 | T038 |  |
| T067 | SYS-BACKUP : vérifier que les jetons restent chiffrés dans les dumps et répéter la restauration | Chezrush | 0,5 | 08/01 | 08/01 | T037, T066 |  |
| T068 | SEC-DEPS : publier le rapport, expliquer la faille ouverte la plus grave, fichier d'exceptions motivées | Chezrush | 0,75 | 09/01 | 10/01 | T061 |  |
| T069 | SYS-SECRETS : masquer les champs sensibles dans les logs et prouver par grep d'un run complet | Membre D | 0,5 | 09/01 | 09/01 | T053 |  |
| T070 | AI-GUARD : corpus de 20 payloads et pseudonymisation/restauration octet par octet | Membre D | 1,5 | 19/12 | 04/01 | T040 |  |
| T071 | AI-GUARD : inspection de la requête sortante, table guard_events, ADR 0009 frontière de confiance | Membre D | 1,5 | 07/01 | 08/01 | T070 |  |
| T072 | ENG-ADR : rédiger l'ADR 0008 CI/CD et déploiement automatique | Chezrush | 0,5 | 16/12 | 16/12 | T046 |  |
| T073 | Mettre en place le déploiement automatique depuis main | Chezrush | 1,5 | 17/12 | 18/12 | T072 |  |
| T074 | Auditer le client web en WCAG AA (axe, Lighthouse, clavier) et corriger | gigabyteZ390 | 1 | 10/01 | 11/01 | T054, T055 |  |
| T075 | Auditer le client Android (Accessibility Scanner, TalkBack, 48 dp, taille de police) et corriger | Membre D | 1 | 12/01 | 13/01 | T059 |  |
| T076 | Rédiger le rapport d'audit d'accessibilité des deux clients | gigabyteZ390 | 0,5 | 14/01 | 14/01 | T074, T075 |  |
| T077 | Vérifier les deux langues sur tout le parcours principal (web et mobile) | R0GW1N | 0,5 | 12/01 | 12/01 | T056, T059 |  |
| T078 | Rédiger HOWTOCONTRIBUTE : ajouter un Service, une Action, une REAction, un type de nœud | R0GW1N | 1 | 09/01 | 10/01 | T053 |  |
| T079 | Finaliser la doc du modèle de workflow, de la sémantique d'échec et du modèle de persistance | R0GW1N | 1 | 11/01 | 11/01 | T053 |  |
| T080 | Compléter le README (installation, API publique, commandes, artefacts, usage de l'IA) | Chezrush | 1 | 11/01 | 12/01 | T060, T073 |  |
| T081 | Rédiger la doc des 8 features avec l'emplacement observable de chaque critère | Chezrush | 1 | 13/01 | 13/01 | T064, T066, T067, T068, T069, T071 |  |
| T082 | Rédiger la fiche de preuve SEC-AUTH | gigabyteZ390 | 0,75 | 12/01 | 12/01 | T064, T065 |  |
| T083 | Rédiger la fiche de preuve SEC-CRYPTO | R0GW1N | 0,75 | 13/01 | 13/01 | T066 |  |
| T084 | Rédiger la fiche de preuve SEC-DEPS | Chezrush | 0,5 | 12/01 | 12/01 | T068 |  |
| T085 | Passer verif-jalon Final et corriger les écarts (quantités sur le client le moins complet) | Membre D | 0,75 | 14/01 | 14/01 | T081, T077, T076 |  |
| T086 | Rédiger le post-mortem (réussites, échecs, changements, preuves qui ont fait changer d'avis) | Membre D | 1 | 15/01 | 15/01 | T085 |  |
| T087 | Mettre à jour les artefacts de planning finaux (prévu vs réalisé, charge réelle) | Chezrush | 0,5 | 15/01 | 15/01 | T085 |  |
| T088 | Enregistrer la démo de secours du produit final | R0GW1N | 0,5 | 15/01 | 15/01 | T085 |  |
| T089 | Préparer la présentation finale et la répéter (oral ENG-ADR sur option écartée tirée au hasard) | Chezrush | 1 | 15/01 | 16/01 | T085 |  |
| T090 | Livrer : tag v1.0.0, CHANGELOG, resynchronisation du dépôt Epitech | Chezrush | 0,25 | 17/01 | 17/01 | T086, T087, T088, T089, T080, T082, T083, T084 |  |
| T091 | Soutenir le jalon Final (présentation et démo en direct) | Chezrush | 0,25 | 18/01 | 20/01 | T090 |  |

## 9. Contrôle de cohérence

Un script de contrôle (hors dépôt) vérifie : chaque tâche a un responsable, début ≤ fin, chaque dépendance existe et se termine au plus tard au début de la tâche, aucune tâche MVP après le 15/12, aucune tâche après le 17/01 sauf la soutenance (T091). Résultat au 01/12 : **aucune erreur**. Le pic de charge journalier le plus élevé est de 1,4 j-p (Membre D, 12/12).

À chaque revue hebdomadaire, le statut des issues dans le Project AREA fait foi ; ce fichier est mis à jour au MVP (T044) et au Final (T087).
