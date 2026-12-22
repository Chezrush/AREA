> **Traduction** de [`plan/taches.md`](../../en/plan/taches.md). En cas d'écart, la version anglaise fait foi.

# Découpage en tâches du projet (Plan → Final)

- **Statut** : Proposé, à valider par le groupe en revue (tâche T002). La répartition du socle est une **proposition** : chacun la corrige selon ce qu'il connaît.
- **Date** : 2026-12-01
- **Source importable** : [`taches.csv`](../../en/plan/taches.csv) (109 tâches, une ligne = une issue du Project Area Main ; dépendances séparées par `;`).
- **Liens** : [`selection-features.md`](selection-features.md) (sélection décidée, 18 points), [`questions-architecture.md`](questions-architecture.md), [`methode-et-outils.md`](methode-et-outils.md) (Kanban, WIP ≤ 2 par personne), fiches [`features/`](features/), [ADR 0003](../adr/0003-modele-moteur-workflows.md).

**Correspondance des responsables** (colonne `responsable`) :

| Prénom | Pseudo GitHub | Features |
|---|---|---|
| raph | gigabyteZ390 | SEC-AUTH (2), SEC-GDPR (2) |
| gab | inconnu à ce jour | ENG-ASYNC (3), ENG-RETRY (2) |
| jerem | R0GW1N | AI-PROMPT (1), AI-REVIEW (2) |
| val | Chezrush (seul administrateur du dépôt : CI, secrets, miroir Epitech) | SYS-K8S (3), SYS-OBS (3) |

## 1. Résumé

| | |
|---|---|
| Tâches | 109 (Plan 6, MVP 43, Final 60) |
| Charge estimée | 100,75 j-p, soit 24,5 à 25,75 j-p par membre |
| Chemin critique MVP | 13 tâches puis la démo, du 01/12 au 15/12, porté surtout par le moteur de workflows (jerem) |
| Marge MVP | **1 jour** (test de bout en bout fini le 13/12, préparation le 14/12, démo le 15/12) |
| Points avec progression observable au MVP | ENG-RETRY 2 + AI-PROMPT 1 + SEC-AUTH 2 + SYS-OBS 3 + ENG-ASYNC 3 = 11 points touchés. Minimum exigé : 18 / 3 = **6** |

Chaque tâche a un verbe et un résultat vérifiable, un responsable, des dates, une estimation et ses dépendances. Les tâches de feature citent les critères d'acceptation qu'elles rendent observables. Les tests unitaires, la mise à jour de l'OpenAPI et de la doc font partie de chaque tâche (définition de « fini », `methode-et-outils.md`) : ils ne sont pas dupliqués en tâches séparées, sauf les tests transverses (conformité OpenAPI, tests fonctionnels, audits).

## 2. Hypothèses (à confirmer)

1. **Date de démo MVP : 15/12/2026** (semaine du 14/12, date exacte sur My non vérifiée).
2. **Vacances de Noël : 19/12 → 04/01**, à confirmer. Capacité **réduite, pas nulle** : 2,4 à 3,5 j-p par membre, sur des tâches petites et indépendantes (services 3 à 6, manifestes K8S, `/metrics`, rétention SEC-GDPR, écran mobile). Aucune tâche du chemin critique n'y est placée.
3. **Capacité** : environ 10 j-p par membre entre le 01/12 et le 15/12 (jours calendaires, week-ends compris). C'est **chargé** : 10 à 11 j-p planifiés par membre sur cette période. Si la revue du 07/12 montre un retard, on coupe dans la liste de la section 4 plutôt que de décaler la démo.
4. Dates en jours calendaires ; une tâche peut commencer le jour où sa dépendance se termine (passage de relais dans la journée).
5. **Sélection décidée** le 01/12 (18 points, [`selection-features.md`](selection-features.md)), révisable une seule fois, en T044 ; après le 15/12, les tâches Final ne font que compléter les critères des 8 features retenues.
6. **Fournisseurs retenus** : Google, Discord, Spotify, GitHub, Twitch, Microsoft (6 services en OAuth2, S = 6 ≥ 5) sur une **bibliothèque de connecteurs** commune (T017). T005 fixe les Actions/REActions (A + R ≥ 10) et les 2 services du MVP (T028, T029) ; les 4 autres arrivent au Final (T049, T050, T051, T097).
7. **Stack** : serveur Go (ADR 0001 Accepté), mobile Expo (ADR 0002 Proposé, comparatif du groupe dans `docs/fr/mobile/` : restent relecture T008, preuve APK en conteneur T009, acceptation T010), moteur ADR 0003, PostgreSQL ADR 0004 (T006), web React + Vite ADR 0005 (Accepté le 08/12, Next.js écarté, T007), hooks ADR 0006.
8. **ADR 0006 à réviser** : ENG-ASYNC exige « *an existing broker or job queue* ». T034 (gab, 02-04/12) compare une file adossée à PostgreSQL (type River) et Redis/NATS par un spike, révise l'ADR 0006 et écrit l'ADR 0010. Les hooks (T023, T024) en dépendent.
9. **Pas d'ADR de session** (décision du groupe) : la stratégie de session est tranchée par le spike T025.
10. **Socle sans feature** : le chiffrement des jetons (ADR 0007, T015, T016, T066) et le scan de dépendances en CI (T035, T061) restent dus par le socle (secrets jamais exposés, CI sur chaque contribution) et ne rapportent pas de points. Les ADR restent dus par le socle (ADR 0008 CI/CD en T072, 0009 stockage des exécutions en T103, 0010 file de travail en T034).
11. **Estimations SYS** : les tâches SYS-K8S + SYS-OBS totalisent 8,75 j-p, sous la fourchette des fiches (12 à 17 j-p). C'est pourquoi val porte le moins de socle au Final : l'écart est absorbé par sa capacité restante.
12. Les fiches ENG-ASYNC, ENG-RETRY (T092) et AI-REVIEW (T093) sont en cours de rédaction le 01/12, fin prévue le 02/12.

## 3. Charge par membre et par jalon (j-p)

| Membre | Plan | MVP | Final | **Total** | dont features | dont socle |
|---|---|---|---|---|---|---|
| raph | 0,5 | 10 | 14,75 | **25,25** | 8,75 | 16,5 |
| gab | 0,5 | 9,5 | 15,25 | **25,25** | 8,25 | 17 |
| jerem | 0,25 | 10,5 | 15 | **25,75** | 8,75 | 17 |
| val | 1,25 | 9,75 | 13,5 | **24,5** | 8,75 | 15,75 |
| **Équipe** | 2,5 | 39,75 | 58,5 | **100,75** | 34,5 | 66,25 |

« Features » compte les tâches de feature, leurs fiches et leur doc (dont le spike T034, qui sert ENG-ASYNC). Répartition dans le temps (j-p planifiés, répartis uniformément sur la durée de chaque tâche) :

| Membre | 01-15/12 | 16-18/12 | Vacances 19/12-04/01 | 05-17/01 |
|---|---|---|---|---|
| raph | 10,5 | 2,35 | 2,4 | 10 |
| gab | 10 | 2 | 3,5 | 9,75 |
| jerem | 10,75 | 2,5 | 3,25 | 9,25 |
| val | 11 | 2 | 3,5 | 8 |

**Logique de la répartition du socle (proposée)**, alignée sur les features de chacun :

- **raph** : services retenus et leurs composants (T005), session (T025), comptes, confirmation par mail, OIDC, cycle de vie des jetons, client web et builder, audit a11y web, présentation. Les callbacks OAuth et la connexion relèvent de SEC-AUTH ; l'export et la suppression de compte de SEC-GDPR.
- **gab** : file de travail (ADR 0006 révisé, ADR 0010), hooks et déduplication, branchement hook → file → moteur, OpenAPI initiale, client mobile (relecture ADR 0002, preuve APK, écrans), audit a11y mobile, services n°4 et n°5, README, post-mortem. ENG-ASYNC et ENG-RETRY touchent le même exécuteur que les hooks.
- **jerem** : persistance (ADR 0004), stockage des jetons (ADR 0007), catalogue et `about.json`, moteur (validation, substitution, exécuteur, historique des runs), tests fonctionnels, écrans web liste/historique, i18n, HOWTOCONTRIBUTE, service n°3. AI-PROMPT et AI-REVIEW sont des types de nœud du moteur. Plus de socle, car ses features sont les plus légères (3 points).
- **val** : squelette Go + Compose, PostgreSQL, CI et scan de dépendances, issues du Project, OAuth2 des services et services MVP n°1-2, test de conformité OpenAPI, ADR 0008 et déploiement automatique, APK dans Compose, service n°6, livraison. Moins de socle au Final : SYS-K8S et SYS-OBS (6 points) sont les features les plus lourdes.

Une tâche de feature sort de son responsable, pour la cohérence technique : T065 (SEC-AUTH sur la connexion mobile, par gab qui construit le mobile). L'écran mobile des revues en attente (T098) reste à jerem et s'appuie sur l'écran liste de gab (T058).

## 4. Chemin critique jusqu'au MVP

Chaîne qui fixe la date (chaque tâche attend la précédente) :

| # | ID | Tâche | Resp. | Dates |
|---|---|---|---|---|
| 1 | T001 | Présenter le plan | val | 01/12 |
| 2 | T002 | Valider sélection, responsables et découpage | raph | 02/12 |
| 3 | T011 | Squelette serveur Go + Docker Compose | val | 02-03/12 |
| 4 | T013 | PostgreSQL + migrations | val | 04/12 |
| 5 | T017 | Abstraction Service/Action/REAction, bibliothèque de connecteurs, registre | jerem | 05/12 |
| 6 | T019 | `GET /about.json` schéma v1 | jerem | 06/12 |
| 7 | T020 | Modèle de workflow + validation à l'enregistrement | jerem | 07-08/12 |
| 8 | T021 | Substitution `{{ }}` | jerem | 09/12 |
| 9 | T022 | Exécuteur, historique des runs, délais | jerem | 10-11/12 |
| 10 | T036 | ENG-ASYNC : file + worker séparé | gab | 11/12 |
| 11 | T030 | Hook → file → moteur | gab | 12/12 |
| 12 | T041 | Workflow de bout en bout (1 déclencheur + condition + 2 réactions) testé en CI | jerem | 13/12 |
| 13 | T045 | Préparer la démo, verif-jalon, enregistrement de secours, tag v0.2.0 | jerem | 14/12 |
| — | T046 | **Démo MVP** | val | **15/12** |

**Branches qui convergent sans marge propre** (marquées `critique = oui` dans le CSV) :

- file et hooks : T034 spike file de travail (02-04/12) → T023 spike déduplication (05-07/12) → T024 hooks (08-10/12) → T036 ;
- authentification et accès délégué : T025 session (03-04/12) → T026 comptes (05-07/12) → T027 OAuth2 + jetons chiffrés (08-09/12) → T028/T029 services MVP (10-11/12) → T030 ;
- builder : T033 builder web minimal (10-12/12) → T041 ;
- choix des services : T005 (02-03/12) → T017.

**Marge : 1 jour.** jerem porte 7 des 13 tâches de la chaîne : c'est le premier risque du MVP. Parades prévues :

- T020 à T022 suivent l'ADR 0003 déjà rédigé, donc pas de temps de conception à ajouter ;
- si T022 glisse, on coupe d'abord (dans cet ordre) : T039 (idempotence, ENG-RETRY reste en progression), T040 (AI-PROMPT), T094 (immuabilité SYS-OBS), confirmation visuelle du builder (workflow enregistré via l'API documentée). Sans ces tâches, ENG-ASYNC (T036), SEC-AUTH (T095, T096) et ENG-RETRY (T037, T038) gardent au moins 7 points en progression observable (10 avec SYS-OBS critère 1, porté par T022), au-dessus des 6 exigés ;
- point d'arrêt : revue du **07/12** (T020 démarré ? T026 et T023 finis ?) et du **11/12** (T022 et T024 finis ?).

## 5. Points du catalogue observables au MVP

« Observable progress on at least one third of the selected catalogue points » (`area-project.pdf`) : il faut 6 points sur 18. Les tâches qui comptent sont marquées ✔ dans la colonne « Point MVP » de la section 8.

| Feature (pts) | Critères observables au 14/12 | Tâches | Complète au MVP ? |
|---|---|---|---|
| ENG-RETRY (2) | 1 à 7 | T037, T038, T039 | oui (visée) |
| AI-PROMPT (1) | 1, 3, 4 | T040 | non (2, 5 au Final) |
| SEC-AUTH (2) | 1, 2, 5, 6, 7 | T095, T096 | non (3, 4, 8 au Final) |
| SYS-OBS (3) | 1, 2 | T022, T094 | non (3 à 6 au Final) |
| ENG-ASYNC (3) | 1, 2 | T034, T036 | non (3, 4, 5 au Final) |
| SEC-GDPR, AI-REVIEW, SYS-K8S | aucun | — | Final |

## 6. Vue d'ensemble (lots et jalons)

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
    Fiches, services, ADR, spikes file/session/hooks :2026-12-01, 7d
    section Socle serveur
    Squelette, base, catalogue, auth, OAuth2   :crit, 2026-12-02, 8d
    Moteur, hooks, file, services 1-2          :crit, 2026-12-07, 7d
    Comptes (mail, OIDC), services 3-6         :2026-12-16, 20d
    section Web
    Pages, catalogue, builder minimal          :2026-12-04, 9d
    Builder complet, historique, tests         :2027-01-05, 5d
    section Mobile
    Relecture ADR 0002, preuve APK             :2026-12-02, 17d
    Client mobile, APK                         :2026-12-19, 23d
    section Features
    ENG-RETRY, AI-PROMPT, SEC-AUTH, SYS-OBS, ENG-ASYNC (MVP) :2026-12-11, 4d
    AI-REVIEW, SEC-GDPR, SYS-K8S, SYS-OBS, ENG-ASYNC, SEC-AUTH :2026-12-16, 27d
    section Doc et vérification
    CI, scan, OpenAPI, test de conformité      :2026-12-03, 10d
    Préparation MVP                            :crit, 2026-12-14, 1d
    Audits a11y, doc, fiches SEC               :2027-01-10, 6d
    Post-mortem, démo de secours, présentation :2027-01-15, 3d
```

## 7. Couverture des exigences

| Exigence du sujet | Tâches |
|---|---|
| Socle : comptes, confirmation, auth locale, OIDC | T025, T026, T031, T047, T048 |
| Accès délégué, jetons chiffrés, cycle de vie, secrets jamais exposés | T015, T016, T027, T052, T066 |
| Catalogue + `about.json` versionné, bibliothèque de connecteurs | T017, T019, T032 |
| Moteur, validation, substitution, ≥ 4 réactions | T020, T021, T022, T041, T053 |
| Hooks + déduplication + file de travail (ADR) | T034, T023, T024, T036, T030 |
| 6 services OAuth2, A + R ≥ 10 | T005, T028, T029, T049, T050, T051, T097 |
| Builder web, client web | T014, T031-T033, T054, T055 |
| Client mobile, URL configurable, APK via Compose | T008-T010, T057-T061 |
| OpenAPI servie + test de conformité | T018, T042 |
| i18n et WCAG AA des deux clients, rapport d'audit | T014, T057, T074-T077 |
| 8 features retenues | SEC-AUTH T095, T096, T062, T065, T082 ; SEC-GDPR T063, T064, T067, T068, T083 ; ENG-ASYNC T034, T036, T100 ; ENG-RETRY T037-T039 ; AI-PROMPT T040, T099 ; AI-REVIEW T069-T071, T098 ; SYS-K8S T105-T108 ; SYS-OBS T022, T094, T101-T104 ; doc T109, T110, T081 |
| ADR | 0003 moteur (rédigé), 0004 persistance T006, 0005 web T007, 0006 hooks révisé + 0010 file de travail T034/T023, 0002 mobile T008-T010, 0007 jetons T015, 0008 CI/CD T072, 0009 stockage unique des exécutions T103 |
| Documentation | T043, T052, T078-T083, T104, T109, T110 |
| Vérification (CI dès la semaine 1, scan de dépendances, tests, déploiement auto) | T012, T035, T041, T042, T053, T056, T061, T073, T085 |
| Jalons (démo, plan mis à jour, secours, post-mortem, présentation) | T044-T046, T086-T091 |

## 8. Tâches Plan et MVP

| ID | Tâche | Resp. | j-p | Début | Fin | Dépend de | Crit. | Point MVP |
|---|---|---|---|---|---|---|---|---|
| T001 | Présenter le plan en soutenance et consigner les retours dans une issue | val | 0,5 | 01/12 | 01/12 | — | **oui** |  |
| T002 | Valider en revue la sélection des 18 points, les responsables, les questions d'architecture et ce découpage | raph | 0,5 | 02/12 | 02/12 | T001 | **oui** |  |
| T003 | Mettre à jour CLAUDE.md (M=4, membres raph/gab/jerem/val, stack, features, prochain jalon MVP) | val | 0,25 | 02/12 | 02/12 | T002 |  |  |
| T004 | Créer les issues du découpage dans le Project AREA avec milestones Plan/MVP/Final | val | 0,5 | 05/12 | 05/12 | T002 |  |  |
| T092 | Rédiger les fiches ENG-ASYNC et ENG-RETRY (critères verbatim, observabilité par critère, jalon) | gab | 0,5 | 01/12 | 02/12 | — |  |  |
| T093 | Rédiger la fiche AI-REVIEW (critères verbatim, observabilité par critère, jalon) | jerem | 0,25 | 01/12 | 02/12 | — |  |  |
| T005 | Définir les Actions/REActions des 6 services retenus sur de vrais besoins (A+R≥10) | raph | 1 | 02/12 | 03/12 | T002 | **oui** |  |
| T006 | Accepter l'ADR 0004 persistance PostgreSQL après relecture croisée | jerem | 0,5 | 02/12 | 02/12 | T002 |  |  |
| T007 | Accepter l'ADR 0005 client web React + Vite après relecture croisée | raph | 0,25 | 02/12 | 02/12 | T002 |  |  |
| T008 | Relire en croisé le comparatif mobile du groupe et l'ADR 0002 (Expo, Proposé) | gab | 0,5 | 02/12 | 03/12 | T002 |  |  |
| T011 | Créer le squelette serveur Go (config par env, logs structurés sans secrets) lancé par docker compose up | val | 1 | 02/12 | 03/12 | T002 | **oui** |  |
| T012 | Mettre en place la CI GitHub Actions lint + test + build sur chaque PR | val | 0,75 | 03/12 | 03/12 | T011 |  |  |
| T013 | Ajouter PostgreSQL à Compose avec migrations versionnées et schéma initial | val | 1 | 04/12 | 04/12 | T011, T006 | **oui** |  |
| T014 | Initialiser le client web React + Vite + TS avec i18n FR/EN et lint, servi par Compose | raph | 0,75 | 04/12 | 04/12 | T007, T012 |  |  |
| T015 | Rédiger l'ADR 0007 stockage des jetons (chiffrement authentifié, key_id, rotation) | jerem | 0,5 | 03/12 | 03/12 | T006 |  |  |
| T016 | Implémenter le module de chiffrement authentifié des jetons ; refus de démarrer sans AREA_TOKEN_KEY | jerem | 1 | 04/12 | 05/12 | T015, T011 |  |  |
| T017 | Définir l'abstraction Service/Action/REAction, la bibliothèque de connecteurs (client OAuth2 commun) et le registre | jerem | 0,75 | 05/12 | 05/12 | T013, T005 | **oui** |  |
| T018 | Écrire la description OpenAPI initiale et la servir avec une interface navigable (Scalar, ADR 0012) | gab | 0,75 | 04/12 | 05/12 | T011 |  |  |
| T019 | Exposer GET /about.json conforme au schéma v1, généré depuis le registre et testé | jerem | 0,5 | 06/12 | 06/12 | T017, T018 | **oui** |  |
| T020 | Implémenter le modèle de workflow et la validation structurelle à l'enregistrement (CRUD /workflows) | jerem | 2 | 07/12 | 08/12 | T019, T013 | **oui** |  |
| T021 | Implémenter la substitution {{ }} : clés déclarées, refus hors déclaration, valeur manquante déterministe | jerem | 1 | 09/12 | 09/12 | T020 | **oui** |  |
| T022 | Implémenter l'exécuteur (chaîne linéaire + condition), l'historique des runs (runs, run_nodes) et les délais par service | jerem | 1,5 | 10/12 | 11/12 | T021 | **oui** | SYS-OBS ✔ |
| T023 | Valider la déduplication des hooks (ADR 0006 révisé) par un spike (occurrence rejouée, redémarrage) | gab | 1 | 05/12 | 07/12 | T013, T034 | **oui** |  |
| T024 | Implémenter les hooks (polling planifié + webhooks) avec déduplication par clé d'occurrence persistée | gab | 2 | 08/12 | 10/12 | T023, T017 | **oui** |  |
| T025 | Choisir la stratégie de session (session opaque ou JWT + refresh rotatif) par un spike mesurant la révocation | raph | 0,75 | 03/12 | 04/12 | T002 | **oui** |  |
| T026 | Implémenter inscription, connexion locale et session conformes à la stratégie retenue en T025 | raph | 1,5 | 05/12 | 07/12 | T025, T013, T018 | **oui** |  |
| T027 | Implémenter le flux OAuth2 de connexion d'un service et le stockage chiffré des jetons (avec refresh) | val | 1,5 | 08/12 | 09/12 | T026, T016, T017 | **oui** |  |
| T028 | Implémenter le service n°1 du MVP (parmi les 6, OAuth2) via la bibliothèque : une Action et une REAction | val | 1 | 10/12 | 11/12 | T027, T024 | **oui** |  |
| T029 | Implémenter le service n°2 du MVP (parmi les 6, OAuth2) via la bibliothèque : deux REActions | val | 1 | 10/12 | 11/12 | T027 | **oui** |  |
| T030 | Brancher les hooks sur le moteur via la file : un événement lance le workflow sans client ouvert | gab | 0,5 | 12/12 | 12/12 | T036, T028 | **oui** |  |
| T031 | Construire les pages web inscription, connexion et déconnexion (i18n, erreurs liées au champ) | raph | 1 | 08/12 | 08/12 | T026, T014 |  |  |
| T032 | Construire les pages web catalogue (depuis /about.json) et connexion des services | raph | 0,75 | 09/12 | 09/12 | T019, T031 |  |  |
| T033 | Construire le builder web minimal : déclencheur, condition, réactions, mapping des clés | raph | 2 | 10/12 | 12/12 | T020, T021, T032 | **oui** |  |
| T034 | Choisir la file de travail (file adossée à PostgreSQL type River vs Redis/NATS) par un spike, réviser l'ADR 0006 et écrire l'ADR 0010 | gab | 1 | 02/12 | 04/12 | T002 | **oui** | ENG-ASYNC ✔ |
| T035 | Ajouter en CI un scan des dépendances serveur + web et un scan hebdomadaire (socle, léger) | val | 0,5 | 05/12 | 05/12 | T012 |  |  |
| T036 | ENG-ASYNC : enfiler le travail et l'exécuter dans un worker séparé ; la requête déclenchante répond avant la fin | gab | 1 | 11/12 | 11/12 | T022, T024, T034 | **oui** | ENG-ASYNC ✔ |
| T037 | ENG-RETRY : réessayer automatiquement les nœuds en échec, nombre borné et délais croissants, politique en configuration | gab | 1 | 12/12 | 13/12 | T022 |  | ENG-RETRY ✔ |
| T038 | ENG-RETRY : conserver le travail épuisé dans un dead letter store consultable et rejouable | gab | 1 | 13/12 | 14/12 | T037 |  | ENG-RETRY ✔ |
| T039 | ENG-RETRY : protéger une REAction à effet de bord par une clé d'idempotence et expliquer retry/persistance/idempotence | gab | 0,75 | 14/12 | 14/12 | T037, T028 |  | ENG-RETRY ✔ |
| T040 | AI-PROMPT : versionner les instructions dans prompts/<nom>/<version>.yaml et fournir make prompt-compare sur une implémentation déterministe | jerem | 1 | 12/12 | 12/12 | T017 |  | AI-PROMPT ✔ |
| T041 | Démontrer un workflow 1 déclencheur + condition + 2 réactions de bout en bout, couvert par un test fonctionnel en CI | jerem | 1 | 13/12 | 13/12 | T030, T033, T029 | **oui** |  |
| T042 | Compléter l'OpenAPI des endpoints MVP et ajouter le test de conformité en CI | val | 0,75 | 12/12 | 12/12 | T018, T026, T020 |  |  |
| T043 | Rédiger la première doc technique (README install/lancement, modèle de workflow, persistance) | val | 0,5 | 14/12 | 14/12 | T041 |  |  |
| T044 | Mettre à jour le plan et rédiger l'analyse des changements (+ décision de révision de la sélection) | val | 0,75 | 14/12 | 14/12 | T041 |  |  |
| T045 | Préparer la démo MVP : passer verif-jalon, script de démo, enregistrement de secours, tag v0.2.0 | jerem | 0,75 | 14/12 | 14/12 | T041, T042, T035, T036, T038, T039, T040, T094, T095, T096 | **oui** |  |
| T046 | Soutenir le jalon MVP (démo en direct) | val | 0,25 | 15/12 | 15/12 | T043, T044, T045 | **oui** |  |
| T094 | SYS-OBS : rendre immuables les runs terminés (refus d'UPDATE en base, test de réécriture) et exposer GET /runs/{id} | val | 0,75 | 13/12 | 13/12 | T022 |  | SYS-OBS ✔ |
| T095 | SEC-AUTH : appliquer une allowlist exacte des redirections et refuser un callback non sollicité ou rejoué | raph | 1 | 13/12 | 13/12 | T027 |  | SEC-AUTH ✔ |
| T096 | SEC-AUTH : limiter le débit inscription/connexion (429 + Retry-After, fenêtre qui expire, pas de verrouillage définitif) | raph | 1 | 14/12 | 14/12 | T026 |  | SEC-AUTH ✔ |

## 9. Tâches Final

| ID | Tâche | Resp. | j-p | Début | Fin | Dépend de | Crit. |
|---|---|---|---|---|---|---|---|
| T009 | Prouver sur le PoC Expo : liste depuis l'API, URL serveur configurable, TalkBack, APK construit en conteneur | gab | 1,5 | 16/12 | 17/12 | T008, T046 |  |
| T010 | Passer l'ADR 0002 client mobile à Accepté (ou le remplacer) selon la preuve T009 | gab | 0,5 | 18/12 | 18/12 | T009 |  |
| T047 | Implémenter la confirmation de compte par mail (jeton à usage unique, expiration, SMTP de dev dans Compose) | raph | 1 | 16/12 | 17/12 | T046 |  |
| T048 | Implémenter la connexion OIDC et le lien identité externe ↔ compte local documenté | raph | 1,5 | 17/12 | 21/12 | T047 |  |
| T049 | Implémenter le service n°3 (parmi les 6) via la bibliothèque : deux composants | jerem | 1 | 22/12 | 04/01 | T046 |  |
| T050 | Implémenter le service n°4 (parmi les 6) via la bibliothèque : deux composants | gab | 1 | 19/12 | 04/01 | T046 |  |
| T051 | Implémenter le service n°5 (parmi les 6) via la bibliothèque : deux composants | gab | 1 | 19/12 | 04/01 | T046 |  |
| T052 | Documenter et tester le cycle de vie des jetons délégués (refresh, révocation, expiration) | raph | 0,75 | 22/12 | 04/01 | T046 |  |
| T053 | Démontrer un workflow utile à 4 réactions ou plus, couvert par un test fonctionnel | jerem | 1 | 05/01 | 06/01 | T049, T050, T051, T097 |  |
| T054 | Compléter le builder web : mapping des données guidé, condition à deux branches, nombre libre de réactions | raph | 2 | 05/01 | 07/01 | T046 |  |
| T055 | Construire les écrans web liste, activation et historique des workflows | jerem | 1 | 16/12 | 18/12 | T046 |  |
| T056 | Ajouter les tests fonctionnels du parcours principal web (inscription → création d'un AREA) | jerem | 1 | 08/01 | 09/01 | T054, T047 |  |
| T057 | Créer le squelette Android avec URL du serveur configurable, i18n FR/EN et connexion | gab | 1,5 | 19/12 | 04/01 | T010, T046 |  |
| T058 | Construire l'écran mobile liste des workflows avec activation/désactivation | gab | 1,5 | 05/01 | 06/01 | T057 |  |
| T059 | Construire l'écran mobile historique des exécutions | gab | 1 | 09/01 | 10/01 | T058, T055 |  |
| T060 | Produire l'APK installable via Docker Compose et l'exposer au client web | val | 1 | 05/01 | 05/01 | T057 |  |
| T061 | Ajouter lint, tests et build mobile à la CI (+ scan de dépendances mobile) | val | 0,5 | 06/01 | 06/01 | T060, T035 |  |
| T062 | SEC-AUTH : protéger le code d'autorisation par PKCE (web) et journaliser les tentatives limitées sans mot de passe | raph | 1 | 05/01 | 06/01 | T095, T096, T048 |  |
| T063 | SEC-GDPR : committer l'inventaire des données personnelles (finalité, stockage, rétention) et la politique des sauvegardes | raph | 0,75 | 18/12 | 18/12 | T046 |  |
| T064 | SEC-GDPR : fixer la rétention des enregistrements d'exécution et l'appliquer par un job de purge testé | raph | 0,75 | 22/12 | 04/01 | T094 |  |
| T065 | SEC-AUTH : démontrer les mêmes protections sur la connexion mobile (PKCE, redirection, rejeu) | gab | 1 | 09/01 | 10/01 | T062, T057 |  |
| T066 | Tester l'absence de jeton dans les logs d'un run complet et outiller la rotation de clé (re-chiffrement) | jerem | 1,5 | 07/01 | 08/01 | T053 |  |
| T067 | SEC-GDPR : exporter ses données depuis le web (GET /me/export, JSON) y compris traces SYS-OBS et runs suspendus AI-REVIEW | raph | 1,25 | 07/01 | 08/01 | T069, T102, T063 |  |
| T068 | SEC-GDPR : supprimer le compte (DELETE /me) avec traces SYS-OBS, revues suspendues et jetons délégués révoqués ou détruits | raph | 1,5 | 09/01 | 10/01 | T067 |  |
| T069 | AI-REVIEW : nœud de revue qui suspend le run (rien après ne s'exécute), persistant au redémarrage, sans appel de modèle | jerem | 1,5 | 16/12 | 18/12 | T046 |  |
| T070 | AI-REVIEW : lister les revues en attente sur le web avec la valeur produite ; l'approbation reprend la chaîne avec la valeur éditée | jerem | 1,5 | 05/01 | 06/01 | T069, T055 |  |
| T071 | AI-REVIEW : terminer en « rejeté » (distinct de « échoué ») et appliquer l'état terminal après le délai configuré | jerem | 1 | 19/12 | 04/01 | T069 |  |
| T072 | Rédiger l'ADR 0008 CI/CD et déploiement automatique | val | 0,5 | 16/12 | 16/12 | T046 |  |
| T073 | Mettre en place le déploiement automatique depuis main | val | 1,5 | 17/12 | 18/12 | T072 |  |
| T074 | Auditer le client web en WCAG AA (axe, Lighthouse, clavier) et corriger | raph | 1 | 10/01 | 11/01 | T054, T055 |  |
| T075 | Auditer le client Android (Accessibility Scanner, TalkBack, 48 dp, taille de police) et corriger | gab | 1 | 12/01 | 12/01 | T059 |  |
| T076 | Rédiger le rapport d'audit d'accessibilité des deux clients | gab | 0,5 | 14/01 | 14/01 | T074, T075 |  |
| T077 | Vérifier les deux langues sur tout le parcours principal (web et mobile) | jerem | 0,5 | 12/01 | 12/01 | T056, T059 |  |
| T078 | Rédiger HOWTOCONTRIBUTE : ajouter un Service, une Action, une REAction, un type de nœud | jerem | 1 | 12/01 | 13/01 | T053 |  |
| T079 | Finaliser la doc du modèle de workflow, de la sémantique d'échec et du modèle de persistance | jerem | 1 | 11/01 | 11/01 | T053 |  |
| T080 | Compléter le README (installation, API publique, commandes, artefacts, usage de l'IA) | gab | 1 | 13/01 | 13/01 | T060, T073, T079 |  |
| T081 | Assembler la doc des 8 features : un lien ou une commande par critère d'acceptation | gab | 0,75 | 14/01 | 14/01 | T062, T065, T068, T104, T108, T109, T110 |  |
| T082 | Rédiger la fiche de preuve SEC-AUTH | raph | 0,75 | 13/01 | 13/01 | T062, T065 |  |
| T083 | Rédiger la fiche de preuve SEC-GDPR | raph | 0,75 | 12/01 | 12/01 | T068 |  |
| T085 | Passer verif-jalon Final et corriger les écarts (quantités sur le client le moins complet) | raph | 0,75 | 15/01 | 15/01 | T081, T077, T076, T082, T083 |  |
| T086 | Rédiger le post-mortem (réussites, échecs, changements, preuves qui ont fait changer d'avis) | gab | 1 | 16/01 | 16/01 | T085 |  |
| T087 | Mettre à jour les artefacts de planning finaux (prévu vs réalisé, charge réelle) | val | 0,5 | 16/01 | 16/01 | T085 |  |
| T088 | Enregistrer la démo de secours du produit final | jerem | 0,5 | 16/01 | 16/01 | T085 |  |
| T089 | Préparer la présentation finale et la répéter | raph | 1 | 16/01 | 16/01 | T085 |  |
| T090 | Livrer : tag v1.0.0, CHANGELOG, resynchronisation du dépôt Epitech | val | 0,25 | 17/01 | 17/01 | T086, T087, T088, T089, T080 |  |
| T091 | Soutenir le jalon Final (présentation et démo en direct) | val | 0,25 | 18/01 | 20/01 | T090 |  |
| T097 | Implémenter le service n°6 (parmi les 6) via la bibliothèque : deux composants | val | 1 | 19/12 | 04/01 | T046 |  |
| T098 | AI-REVIEW : afficher sur mobile les revues en attente en lecture seule (action réservée au web) | jerem | 0,75 | 09/01 | 09/01 | T070, T058 |  |
| T099 | AI-PROMPT : choisir la version par configuration du nœud (rollback au run suivant) et committer 10 entrées + 2 comparaisons datées | jerem | 1,25 | 19/12 | 04/01 | T040 |  |
| T100 | ENG-ASYNC : arrêter le worker, enfiler, redémarrer sans perte ; capacité par configuration ; délais tiers bornés documentés | gab | 1,5 | 07/01 | 08/01 | T036 |  |
| T101 | SYS-OBS : exposer GET /metrics (format Prometheus : nombre de runs, taux d'échec, durée) calculé depuis la table runs | val | 1 | 19/12 | 04/01 | T094 |  |
| T102 | SYS-OBS : provisionner Prometheus et Grafana dans Compose, tableau peuplé après quelques runs sans réglage manuel | val | 1 | 06/01 | 07/01 | T101 |  |
| T103 | SYS-OBS : écran web « Activité » (runs sur une période, AREA les plus en échec) et ADR 0009 stockage unique des exécutions | val | 1,5 | 07/01 | 08/01 | T102, T055 |  |
| T104 | SYS-OBS : rédiger docs/fr/features/sys-obs.md (emplacement observable de chaque critère) | val | 0,25 | 13/01 | 13/01 | T103 |  |
| T105 | SYS-K8S : versionner les manifestes (deployments, services, ingress, ConfigMap, Secret depuis exemple) avec sondes minimales | val | 1,5 | 19/12 | 04/01 | T046 |  |
| T106 | SYS-K8S : lancer le produit sur un cluster local (kind ou k3d), web accessible par l'Ingress | val | 1 | 09/01 | 09/01 | T105, T060 |  |
| T107 | SYS-K8S : passer serveur et worker à 2 réplicas ; supprimer un pod pendant une boucle curl qui reste verte | val | 1 | 10/01 | 10/01 | T106, T100 |  |
| T108 | SYS-K8S : répéter le diagnostic d'un composant volontairement cassé (get, describe, logs) et le documenter | val | 0,75 | 11/01 | 11/01 | T107 |  |
| T109 | ENG-RETRY/ENG-ASYNC : rédiger docs/fr/features (emplacement observable de chaque critère) | gab | 0,5 | 11/01 | 11/01 | T100, T039 |  |
| T110 | AI-PROMPT/AI-REVIEW : rédiger docs/fr/features (emplacement observable de chaque critère) | jerem | 0,5 | 10/01 | 10/01 | T098, T099, T071 |  |

## 10. Contrôle de cohérence

Un script de contrôle (hors dépôt) vérifie : responsable ∈ {raph, gab, jerem, val}, début ≤ fin, chaque dépendance existe et se termine au plus tard au début de la tâche, aucune tâche MVP après le 15/12, aucune tâche après le 17/01 sauf la soutenance (T091), et calcule charges et chemin critique. Résultat au 01/12 : **aucune erreur**. Le pic journalier le plus élevé est de 1,3 j-p (raph, 07/01).

À chaque revue hebdomadaire, le statut des issues dans le Project Area Main fait foi ; ce fichier est mis à jour au MVP (T044) et au Final (T087).
