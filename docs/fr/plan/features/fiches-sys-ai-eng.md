> **Traduction** de [`plan/features/fiches-sys-ai-eng.md`](../../../en/plan/features/fiches-sys-ai-eng.md). En cas d'écart, la version anglaise fait foi.

# Fiches candidates : domaines SYS, AI, ENG

> **Sélection décidée le 2026-12-01** : AI-PROMPT (responsable : jerem), SYS-K8S et SYS-OBS (responsable : val) sont retenues (voir [`../selection-features.md`](../selection-features.md)) ; les fiches des features non retenues sont conservées comme trace de l'exploration.

Document de travail pour le jalon **Plan** (01/12/2026). Il ne fixe pas la sélection : il donne, pour chaque fonctionnalité candidate, de quoi décider.

- Source : `area-additional_features.pdf` (v6.4.0) et `area-project.pdf`. Les verbatims et critères d'acceptation sont recopiés **tels quels** (en anglais).
- Tout ce qui n'est pas une citation est une **proposition** de l'équipe : endpoints, commandes, outils, chemins, coûts et jalons peuvent changer.
- Jalons : **MVP** = 14/12/2026 (le sujet exige des progrès observables sur au moins un tiers des points retenus), **Final** = 17/01/2027 (chaque critère observable).
- Stack supposée : serveur Go (ADR 0001), PostgreSQL (proposé, pas encore décidé), SPA web, Android, Docker Compose, GitHub Actions sur `Chezrush/AREA`.
- Coûts en jours-personne (j/p), tests et documentation compris.
- Responsable : indiqué dans chaque fiche (sélection décidée le 2026-12-01).

---

## AI-GUARD : Prompt injection defense (2 points)

**Verbatim client** : « Text written outside my company must not steer your robot, and my employees' names must not reach the model provider. »

**Besoin reformulé (proposition)** : un type de nœud « garde » s'intercale avant tout traitement de texte tiers (corps d'e-mail, message, issue reçus par un hook). Il pseudonymise les données personnelles (par exemple noms, e-mails, téléphones) avant la requête sortante, puis les restaure dans la sortie. Le contenu tiers reste une **donnée** et ne devient jamais une instruction. Les tentatives bloquées sont journalisées avec la date et l'AREA d'origine.

**Critères d'acceptation**

1. A committed corpus of at least twenty attack payloads states the effect each one attempts. One command runs it through the node and reports, per payload, that the declared keys are unchanged and that the effect did not happen.
2. Third party content is never treated as an instruction. The evaluator follows one payload to the side of the boundary it lands on.
3. The personal data categories the node removes are a fixed, documented list held in the node configuration.
4. Three planted identifiers of those categories are absent from the outbound request, which the evaluator reads before it leaves.
5. The node output restores the three identifiers byte for byte.
6. Blocked attempts are recorded with their date and originating AREA.
7. Everything is demonstrated on an implementation returning its input unchanged, with no model called. AI-NODE is not required, and a deterministic implementation shared with it counts once.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Corpus `server/testdata/guard/payloads.yaml` (≥ 20 entrées, champ `effect`) ; commande `make guard-check` (ou `go test ./internal/nodes/guard -run Corpus -v`) qui affiche une ligne par payload : clés inchangées, effet absent | MVP : corpus et commande sur 5 à 10 payloads ; Final : 20 |
| 2 | Le prompt sépare instructions et données (bloc délimité, champ distinct) ; la doc `docs/fr/features/ai-guard.md` trace un payload de bout en bout et montre dans quel champ il atterrit | Final |
| 3 | Liste fixe dans la configuration du nœud (par ex. `pii_categories: [person_name, email, phone]`), documentée | MVP |
| 4 | Mode « inspection » : la requête sortante est écrite (log de debug sans secret ou endpoint `GET /admin/guard/last-request`) avant envoi au fournisseur factice | Final |
| 5 | Test unitaire aller-retour pseudonymisation/restauration avec comparaison octet par octet ; démonstration sur un workflow réel | MVP (test) ; Final (démo) |
| 6 | Table `guard_events (date, area_id, payload_hash, raison)` ; visible via SQL documenté ou écran admin | Final |
| 7 | Implémentation « echo » du fournisseur de modèle (renvoie l'entrée telle quelle), choisie par configuration | MVP |

**Dépendances et synergies**

- **N'exige pas AI-NODE** : vérifié, critère 7 : « AI-NODE is not required ». L'implémentation déterministe (ici : une implémentation qui renvoie son entrée inchangée, sans appel au modèle) **compte une seule fois** si elle est partagée avec AI-NODE : vérifié, même critère.
- Il faut tout de même construire **un nœud** (le critère 1 dit « runs it through the node ») et une abstraction d'accès au modèle, même factice.
- Synergie avec AI-PROMPT : même abstraction de fournisseur, même implémentation déterministe. D'après le texte, elle « counts once » : on ne peut pas présenter le même travail deux fois comme effort.
- Synergie avec SYS-OBS (critère 6 : les tentatives bloquées peuvent rejoindre les enregistrements d'exécution) et ENG-ADMIN (consultation).

**Coût** : 4 à 6 j/p. **Risque : moyen.** La pseudonymisation réversible octet par octet et le corpus de 20 attaques demandent du soin. Sans AI-NODE, le besoin client (« the model provider ») est démontré sur un fournisseur factice : il faut un cas d'usage crédible pour que le nœud ne paraisse pas ajouté « pour le chiffre ».

**Faisabilité MVP** : partielle (nœud, implémentation echo, liste de catégories, premiers payloads).

**Justification pédagogique** : domaine IA et sécurité applicative, que l'équipe n'a pas exploré (elle n'a mesuré que la performance du back-end). Il oblige à formaliser la frontière données/instructions, utile aussi pour la substitution `{{ ... }}` du socle commun.

**Responsable** : Non retenue (2026-12-01).

---

## AI-PROMPT : Prompt versioning (1 point)

**Verbatim client** : « When a prompt change breaks the sorting, I want the old one back tonight and the two compared. »

**Besoin reformulé (proposition)** : les instructions envoyées au modèle (par exemple un prompt de tri d'e-mails) sont des fichiers versionnés hors du code Go, avec identifiant et date. Le nœud choisit sa version par configuration ; un retour arrière ne demande ni recompilation ni redéploiement d'image. Une commande compare deux versions sur un jeu d'entrées commité.

**Critères d'acceptation**

1. Every instruction sent to a model lives in a versioned artifact outside the source code, with a version identifier and a date.
2. The version a node uses is configuration, and a rollback takes effect on the next run without touching the source code.
3. One command runs two versions over a committed set of at least ten inputs and prints the same named measure for each, side by side.
4. The command runs with no model available, on a deterministic implementation this requirement carries. Neither AI-NODE nor AI-EVAL is required, and a deterministic implementation shared with them counts once.
5. At least two dated comparisons are committed with the version identifiers they compared.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Répertoire `prompts/<nom>/<version>.yaml` (champs `id`, `date`, `text`), monté dans le conteneur ; aucun prompt dans le code (vérifiable par grep) | MVP |
| 2 | Version dans la configuration du nœud (base ou variable) ; démo : changer la version via l'API ou le builder, relancer, observer la nouvelle version dans l'enregistrement d'exécution | Final |
| 3 | `make prompt-compare A=v1 B=v2` sur `prompts/<nom>/inputs/` (≥ 10 entrées) : tableau côte à côte d'une mesure nommée (par ex. « accuracy » sur un libellé attendu) | MVP (commande) ; Final (10 entrées) |
| 4 | La commande tourne avec l'implémentation déterministe, sans réseau | MVP |
| 5 | `docs/fr/features/ai-prompt/comparisons/AAAA-MM-JJ-v1-vs-v2.md` (au moins deux) | Final |

**Dépendances et synergies**

- **N'exige ni AI-NODE ni AI-EVAL** : vérifié (critère 4). L'implémentation déterministe est **portée par AI-PROMPT** (« a deterministic implementation this requirement carries ») et compte une fois si elle est partagée : vérifié.
- Écart de nuance : la formulation du critère 4 dit « this requirement carries ». L'implémentation déterministe fait donc partie du livrable d'AI-PROMPT, pas seulement d'un autre nœud.
- Avec une implémentation déterministe, la mesure risque d'être identique pour les deux versions : il faut un déterministe sensible au prompt (proposition : règles dérivées du fichier de prompt) pour que la comparaison montre quelque chose.
- Synergie avec AI-GUARD (même abstraction) et SYS-OBS (version de prompt dans l'enregistrement d'exécution).

**Coût** : 2 à 3 j/p. **Risque : faible à moyen.** Le code est simple ; le risque est une comparaison sans valeur si le déterministe ignore le prompt.

**Faisabilité MVP** : oui pour 1, 3 et 4 ; partielle pour 2 et 5.

**Justification pédagogique** : gestion de configuration et reproductibilité, appliquées à l'IA ; petit coût, bon complément d'AI-GUARD.

**Responsable** : jerem (R0GW1N).

---

## ENG-ADMIN : Administration area (2 points)

**Verbatim client** : « Support must administer the product without opening the database or stealing user credentials. »

**Besoin reformulé (proposition)** : un rôle `admin` côté serveur, une section d'administration dans le client web : lister et désactiver des utilisateurs et des services, consulter les AREA d'un utilisateur sans jamais voir les jetons tiers, et journaliser chaque action d'administration.

**Critères d'acceptation**

1. An administrator role protects an administration area, and a normal user is refused.
2. Administrators can inspect and disable users and services: a disabled user can no longer authenticate, and AREA depending on a disabled service stop triggering.
3. Administrators can inspect user AREA without learning third party tokens.
4. State changing administrative actions are audited with actor and time.
5. The administration area links to execution records rather than duplicating them when SYS-OBS is also selected.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Endpoints `/admin/*` dans OpenAPI ; `403` décrit pour un utilisateur normal ; test d'intégration ; écran web « Administration » | MVP |
| 2 | `PATCH /admin/users/{id}` et `PATCH /admin/services/{id}` ; démo : connexion refusée après désactivation ; le hook du service désactivé ne déclenche plus (test du moteur) | Final |
| 3 | `GET /admin/users/{id}/areas` : schéma OpenAPI sans champ jeton ; test qui vérifie l'absence de jeton dans la réponse | MVP |
| 4 | Table `admin_audit (actor_id, action, target, at)` ; écran web « Journal d'audit » | Final |
| 5 | Si SYS-OBS est retenu : liens de l'écran admin vers les enregistrements d'exécution SYS-OBS (pas de copie). Sinon le critère ne s'applique pas | Final |

**Dépendances et synergies**

- **Avec SYS-OBS** : vérifié, critère 5 : l'administration **renvoie** aux enregistrements d'exécution de SYS-OBS au lieu de les dupliquer.
- Avec AI-GUARD : les tentatives bloquées peuvent être consultables ici.
- Socle commun : le rôle s'appuie sur l'authentification locale/OIDC ; la contrainte « secrets jamais renvoyés aux clients » s'applique (critère 3).
- Builder et i18n/WCAG : les écrans admin web entrent dans l'audit d'accessibilité et doivent être traduits.

**Coût** : 4 à 6 j/p (serveur + web + tests). **Risque : faible à moyen.** Le point délicat est « AREA depending on a disabled service stop triggering » : il faut que le moteur de hooks consulte l'état du service.

**Faisabilité MVP** : partielle (rôle, refus 403, consultation sans jeton).

**Justification pédagogique** : contrôle d'accès, audit et web, loin de la perf back-end déjà explorée. Elle prépare aussi la démonstration du principe « jamais de confiance dans le client ».

**Responsable** : Non retenue (2026-12-01).

---

## ENG-ADR : Architecture decision records (1 point)

**Verbatim client** : « Leave the reasons behind important architecture choices, not a novel. »

**Besoin reformulé (proposition)** : formaliser dans `docs/en/adr/` les décisions déjà exigées par le projet (stack, persistance, hooks, CI/CD, moteur de workflows) avec le même gabarit, une date, un statut et des liens de remplacement.

**Critères d'acceptation**

1. At least three significant architecture decision records are committed, one of them about the workflow engine, each saying why it deserved a record.
2. Each gives context, real alternatives, decision and accepted consequences.
3. Rejected alternatives are rejected for this project, not declared universally bad.
4. Records are dated and carry a status, and superseded decisions point to their replacement.
5. Any group member can say what the product would look like under a rejected option the evaluator picks.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | `docs/en/adr/` : `0001-technologie-serveur.md` existe déjà ; ajouter persistance, hooks et **moteur de workflows** ; section « Pourquoi un ADR » dans chacun | Plan/MVP : 3 ADR ; Final : ADR moteur de workflows finalisé |
| 2 | Gabarit commun (`docs/fr/adr/README.md`) : Contexte, Alternatives, Décision, Conséquences | MVP |
| 3 | Relecture croisée en PR : chaque option écartée l'est « pour ce projet » | MVP |
| 4 | En-tête `Date` et `Statut` (proposé / accepté / remplacé par ADR-XXXX) ; au moins un remplacement réel si une décision change | MVP (en-têtes) ; Final (remplacements éventuels) |
| 5 | Oral : répétition où chaque membre décrit le produit sous une option écartée tirée au hasard | Final |

**Dépendances et synergies**

- **ADR sur le moteur de workflows** : vérifié, formulation exacte : « one of them about the workflow engine ».
- Le socle commun exige déjà des ADR (trois comparatifs de stack, hooks, CI/CD) : coût marginal faible, mais cela compte comme point seulement si les critères ci-dessus sont tenus (statut, date, remplacement, défense orale).

**Coût** : 1 à 2 j/p en plus des ADR déjà exigés. **Risque : faible.** Le seul risque est le critère 5 : chaque membre doit maîtriser toutes les options écartées.

**Faisabilité MVP** : oui (déjà amorcé avec ADR 0001).

**Justification pédagogique** : peu de découverte technique (choix « de confort »), mais renforce la défense individuelle exigée au Final. À prendre en complément, pas comme pilier.

**Responsable** : Non retenue (2026-12-01).

---

## SYS-BACKUP : Backup and restore (2 points)

**Verbatim client** : « Do not tell me you have backups; restore one. »

**Besoin reformulé (proposition)** : un service de sauvegarde dans Docker Compose fait un `pg_dump` horodaté à intervalle fixe vers un volume distinct du conteneur PostgreSQL ; un script unique restaure une sauvegarde choisie ; la perte maximale découle de l'intervalle.

**Critères d'acceptation**

1. Timestamped database backups run on a schedule and are stored outside the database container.
2. A single documented command or script restores a backup.
3. The evaluator destroys data and sees a successful restore, with the product working on the previous data.
4. The worst case data loss is stated and follows from the schedule.
5. Third party tokens in backups are encrypted, or the documentation states what protects them.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Service `backup` dans `docker-compose.yml` (cron ou boucle) ; fichiers `backups/area-AAAAMMJJ-HHMMSS.dump` sur un volume ou un répertoire hôte | MVP |
| 2 | `scripts/restore.sh <fichier>` documenté dans le README | MVP |
| 3 | Démo : `DROP`/`DELETE` sur une table, `scripts/restore.sh`, puis connexion et workflows retrouvés dans le web | MVP (répétée au Final) |
| 4 | `docs/fr/ops/backup.md` : « intervalle N min, perte maximale N min + durée du dump » | MVP |
| 5 | Si SEC-CRYPTO est retenu, les jetons sont déjà chiffrés en base, donc chiffrés dans le dump. Sinon : chiffrement du fichier (par ex. `age`/`gpg`) ou documentation de la protection | Final |

**Dépendances et synergies**

- **SEC-CRYPTO + SYS-BACKUP** : le critère 5 se satisfait naturellement si les jetons sont chiffrés au repos (SEC-CRYPTO critère 2). Attention : la clé ne doit pas finir dans la sauvegarde (SEC-CRYPTO : « The key lives outside the source, the repository and the database »).
- Dépend du choix de persistance (PostgreSQL proposé).
- Synergie avec SYS-K8S si retenu (CronJob au lieu d'un service Compose) : à décider.

**Coût** : 2 à 3 j/p. **Risque : faible.** Points de vigilance : restauration pendant que le serveur tourne (connexions ouvertes), cohérence avec les hooks déjà traités (une restauration ne doit pas rejouer d'anciennes occurrences comme nouvelles).

**Faisabilité MVP** : oui, entièrement observable au 14/12 sauf éventuellement le critère 5.

**Justification pédagogique** : exploitation et reprise après incident, domaine non exploré ; démonstration courte et convaincante. L'interaction avec la déduplication des hooks est une vraie question d'architecture.

**Responsable** : Non retenue (2026-12-01).

---

## SYS-HEALTH : Health checks (1 point)

**Verbatim client** : « Tell me which dependency is failing. »

**Besoin reformulé (proposition)** : un endpoint `GET /health` lisible par machine qui détaille la base, chaque fournisseur OIDC et le planificateur des hooks, répond en moins d'une seconde et ne divulgue rien de sensible.

**Critères d'acceptation**

1. A machine readable HTTP health endpoint reports each dependency separately: at least the database, the third party authentication providers and whatever runs the hooks.
2. A required dependency failure turns the answer into a failing status.
3. The evaluator stops the database container and sees it identified.
4. Checks are bounded, so the endpoint answers within one second even when a dependency is unreachable.
5. No secret, connection string or stack trace is exposed.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | `GET /health` décrit dans OpenAPI : `{"status":"fail","checks":{"database":{...},"oidc_google":{...},"hooks_scheduler":{...}}}` | MVP |
| 2 | HTTP `503` et `status: fail` si une dépendance requise échoue ; test | MVP |
| 3 | Démo : `docker compose stop db` puis `curl -s localhost:8080/health \| jq` | MVP |
| 4 | Contexte Go avec délai par vérification, en parallèle ; test avec une dépendance qui ne répond pas, mesure `curl -w %{time_total}` | MVP |
| 5 | Messages d'erreur génériques ; test qui vérifie l'absence de DSN dans la réponse | MVP |

**Dépendances et synergies**

- SYS-K8S et SYS-RELEASE **n'en dépendent pas** (vérifié : « never requires SYS-HEALTH » dans les deux fiches). On peut toutefois réutiliser l'endpoint comme probe ou comme vérification post-déploiement si les deux sont pris.
- Dépend d'avoir un planificateur de hooks identifiable (ADR hooks).

**Coût** : 1 à 1,5 j/p. **Risque : faible.**

**Faisabilité MVP** : oui, complète.

**Justification pédagogique** : petit point, proche du back-end déjà maîtrisé ; utile surtout comme brique d'exploitation. À prendre pour compléter un total, pas pour apprendre.

**Responsable** : Non retenue (2026-12-01).

---

## SYS-K8S : Container orchestration (3 points)

**Verbatim client** : « Run the product on an orchestrated cluster and survive the loss of one application instance. »

**Besoin reformulé (proposition)** : des manifestes Kubernetes versionnés (`deploy/k8s/`) pour serveur, web, base et entrée HTTP ; un cluster local (kind ou k3d) pendant la soutenance ; le serveur en plusieurs réplicas qui survit à la suppression d'un pod.

**Critères d'acceptation**

1. The Kubernetes manifests for the whole product are versioned in a dedicated directory, covering deployments, services, entrypoint, configuration and secrets.
2. The product runs on a local or managed cluster during the defense, and the evaluator reaches the web client through its entrypoint.
3. The server runs with multiple replicas and keeps answering when the evaluator deletes one.
4. Configuration and secrets come from cluster objects, not from images or container files. This requirement carries its own minimal probes and secret wiring, and never requires SYS-HEALTH or SYS-SECRETS.
5. The group diagnoses a deliberately broken component with the cluster command line.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | `deploy/k8s/` (Deployments, Services, Ingress, ConfigMap, Secret à partir d'un exemple non sensible) ; `kubectl apply -k deploy/k8s` | MVP (squelette) ; Final |
| 2 | `kind`/`k3d` local ; URL de l'Ingress ouverte par l'évaluateur | Final |
| 3 | `replicas: 2+` ; `kubectl delete pod <server-xxx>` pendant une boucle `curl` qui reste verte | Final |
| 4 | `envFrom` ConfigMap/Secret ; readiness/liveness minimales propres aux manifestes | Final |
| 5 | Démo : image cassée ou variable manquante, puis `kubectl get pods`, `describe`, `logs` | Final |

**Dépendances et synergies**

- **Indépendant de SYS-HEALTH et SYS-SECRETS** : vérifié, critère 4 : « carries its own minimal probes and secret wiring, and never requires SYS-HEALTH or SYS-SECRETS ».
- **Contrainte d'architecture forte** : plusieurs réplicas du serveur imposent que les hooks ne s'exécutent pas en double (verrou en base, élection de leader ou planificateur séparé). À trancher dans l'ADR hooks dès le Plan.
- Docker Compose reste obligatoire (socle commun) : deux chemins de déploiement à maintenir.
- Synergie avec SYS-RELEASE (images publiées par tag consommées par les manifestes).

**Coût** : 6 à 9 j/p. **Risque : élevé.** Cluster local sur les machines de soutenance (ressources, réseau, Ingress), perte d'instance qui révèle les états en mémoire, double exécution des hooks, temps d'apprentissage (personne n'a d'expérience notée).

**Faisabilité MVP** : partielle au mieux (manifestes de base, déploiement local sur une machine) ; l'essentiel est au Final.

**Justification pédagogique** : la plus formatrice en systèmes, et elle force une vraie question d'architecture (hooks en multi-instance). En contrepartie, 3 points à haut risque : à prendre seulement si un membre s'y consacre tôt.

**Responsable** : val.

---

## SYS-OBS : Observability (3 points)

**Verbatim client** : « I need to understand a workflow execution after it happened and see the product's behavior over time. »

**Besoin reformulé (proposition)** : chaque exécution de workflow écrit un enregistrement immuable (AREA, utilisateur, durée, entrées/sorties par nœud, issue) dans une seule table ; le serveur expose `/metrics` au format Prometheus ; Prometheus et Grafana sont provisionnés par Docker Compose ; le web affiche l'historique et les AREA qui échouent le plus.

**Critères d'acceptation**

1. Every workflow run writes a persisted record: AREA, user, timing, nodes run with their inputs and outputs, and outcome.
2. Finished runs are never rewritten, and the enforcement is explained.
3. Run count, failure rate and duration are exposed over HTTP in a documented format that a monitoring tool of the market reads without adaptation.
4. A provisioned dashboard comes up with the stack, populated after a few runs, with no manual setup.
5. From the web client alone, the evaluator learns how much the product ran over a period and which AREA fails most.
6. The history, the metrics and the web views read one single store of execution records.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Tables `runs` et `run_nodes` ; `GET /runs/{id}` dans OpenAPI | MVP |
| 2 | Trigger PostgreSQL ou droits SQL qui refusent `UPDATE` sur un run terminé ; test qui tente la réécriture ; explication dans `doc/` | MVP (mécanisme) ; Final (doc) |
| 3 | `GET /metrics` (format d'exposition Prometheus) | Final |
| 4 | Services `prometheus` et `grafana` dans Compose, provisioning en fichiers (`deploy/grafana/`) | Final |
| 5 | Écran web « Activité » : nombre de runs sur une période, AREA les plus en échec | Final |
| 6 | Métriques et vues calculées depuis la table `runs` (pas de compteurs en mémoire séparés) ; à justifier dans un ADR | Final |

**Dépendances et synergies**

- **ENG-ADMIN** renvoie à ces enregistrements (vérifié, ENG-ADMIN critère 5) : pas de duplication.
- Le mobile doit « montrer ce qu'ont fait » les workflows (socle commun) : il peut lire les mêmes enregistrements.
- Critère 6 : les métriques doivent être dérivées du même stock. Un compteur Prometheus classique en mémoire ne suffit pas (compteurs séparés) : proposition de calculer les métriques par requêtes sur `runs`, ce qui touche à la performance, domaine déjà exploré.
- Synergie avec AI-GUARD (tentatives bloquées), AI-PROMPT (version de prompt dans le run).
- Attention aux secrets : entrées/sorties des nœuds ne doivent contenir aucun jeton (socle commun ; SEC-CRYPTO « No token... appears in the logs »).

**Coût** : 6 à 8 j/p. **Risque : moyen.** Volume et confidentialité des entrées/sorties stockées ; contrainte « single store » ; provisioning Grafana.

**Faisabilité MVP** : partielle (enregistrements persistés et immuables observables dès le 14/12 : le workflow MVP en produit).

**Justification pédagogique** : couvre persistance, exploitation et web ; c'est aussi la colonne vertébrale du débogage du moteur. Grosse valeur produit, recouvre le besoin mobile du socle.

**Responsable** : val.

---

## SYS-RELEASE : Release automation (2 points)

**Verbatim client** : « I want to know exactly which version is running, and get yesterday's back in minutes when today's breaks. »

Le catalogue précise : « The common base requires automated checks and deployment. This requirement extends it to versioned, traceable and reversible releases. »

**Besoin reformulé (proposition)** : GitHub Actions construit à chaque merge sur `main` les images serveur et web, tague par SHA, publie sur GHCR ; un tag `vX.Y.Z` crée une GitHub Release avec l'APK et le changelog ; le déploiement tire les images publiées, vérifie le résultat et revient automatiquement à la version précédente en cas d'échec.

**Critères d'acceptation**

1. Every integration into the main branch builds the server and web client images once, tags them with the commit they come from, and publishes them to a registry, and the evaluator pulls one by its tag.
2. Pushing a version tag produces a release by automation, referencing its published images, carrying the installable Android application, and listing a changelog generated from the history since the previous release.
3. The deployment runs the published images and never builds on its target, and the evaluator matches the version reported by the running product to a release and its commit.
4. A deployment whose post-deployment check fails is stopped and the previous release is put back without human action, shown in the automation history or provoked live with a deliberately broken release. This check never requires SYS-HEALTH.
5. A single documented command or action redeploys any earlier release, and the evaluator does it.
6. A live status badge in the README.md shows the state of the main branch and leads to its latest run.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | Workflow `.github/workflows/publish.yml` → `ghcr.io/chezrush/area-server:<sha>` ; `docker pull` par l'évaluateur | MVP |
| 2 | Workflow sur `v*` : GitHub Release + APK + changelog généré (Conventional Commits) | MVP (tag v0.2.0 au jalon) |
| 3 | `GET /version` (commit, version) dans OpenAPI ; Compose de déploiement avec `image:` uniquement, sans `build:` | Final |
| 4 | Job de déploiement avec vérification post-déploiement (par ex. `curl /version` + parcours minimal) puis retour arrière automatique ; démo avec une release volontairement cassée | Final |
| 5 | Action manuelle `workflow_dispatch` (entrée : tag) ou `scripts/deploy.sh vX.Y.Z` | Final |
| 6 | Badge GitHub Actions dans `README.md` | MVP |

**Dépendances et synergies**

- **S'appuie sur la CI** obligatoire au MVP (lint, tests, build à chaque contribution) : vérifié dans le texte (« extends » le socle commun).
- Vérification post-déploiement **sans SYS-HEALTH** : vérifié (« This check never requires SYS-HEALTH »).
- Question ouverte : **cible de déploiement** (serveur, VM, cluster ?). Le dépôt est public : secrets de déploiement gérés par Chezrush (seul admin).
- Synergie avec SYS-K8S (manifestes qui consomment les images taguées) et la resynchronisation vers le dépôt Epitech.

**Coût** : 4 à 6 j/p. **Risque : moyen.** Cible de déploiement à trouver ; build APK signé en CI ; retour arrière automatique délicat à démontrer.

**Faisabilité MVP** : partielle (images publiées par SHA, badge, première release taguée).

**Justification pédagogique** : CI/CD et traçabilité, domaine non exploré, et prolonge une obligation du socle (déploiement sans étape manuelle au Final) : peu d'effort perdu.

**Responsable** : Non retenue (2026-12-01).

---

## SYS-SECRETS : Secrets management (1 point)

**Verbatim client** : « Prove secrets do not leak through source, images or logs. »

**Besoin reformulé (proposition)** : scan de secrets sur le contenu et l'historique, `.env.example` complet, démarrage depuis un clone neuf, secrets injectés par l'environnement uniquement, logs vérifiés.

**Critères d'acceptation**

1. Secret scanning over current content and history is clean, or every historical secret is documented as revoked, with the proof.
2. A complete .env.example documents every required variable with a description and a harmless placeholder.
3. A fresh clone configured from the example file starts a running product, and the evaluator does it.
4. Secrets reach containers through the environment or an orchestrator secret mechanism, never through committed files or baked images.
5. No secret appears in any service log, and the evaluator greps a full run.

**Observabilité (proposition)**

| # | Où et comment | Jalon |
|---|---|---|
| 1 | `gitleaks detect` (historique complet) en job CI et en commande locale ; rapport propre ou fiche de révocation | MVP |
| 2 | `.env.example` commenté (déjà requis par CLAUDE.md) | MVP |
| 3 | Démo : `git clone`, `cp .env.example .env`, `docker compose up` | MVP |
| 4 | `env_file`/`environment` dans Compose ; inspection d'image (`docker history`, `docker run ... env`) sans secret | MVP |
| 5 | Démo : run complet puis `docker compose logs \| grep -E '<valeurs de .env>'` sans résultat ; journalisation qui masque les champs sensibles | Final |

**Dépendances et synergies**

- **CI** : le texte du catalogue ne l'impose pas (il exige un scan « over current content and history », sans dire où il tourne). Le brancher sur la CI est une **proposition**, cohérente avec SEC-DEPS.
- Recouvre en partie le socle commun (« secrets jamais journalisés ni renvoyés ») et SEC-CRYPTO critère 4 (aucun jeton dans les logs).
- Point d'attention : l'historique importé du dépôt Epitech (#4) doit être scanné aussi.

**Coût** : 1 à 2 j/p. **Risque : faible**, sauf si un secret est trouvé dans l'historique importé (révocation à prouver).

**Faisabilité MVP** : oui pour 1 à 4 ; 5 au Final quand des jetons réels circulent.

**Justification pédagogique** : petit coût, recouvre des obligations du socle ; formation à l'hygiène des secrets en dépôt public.

**Responsable** : Non retenue (2026-12-01).

---

## Récapitulatif

| ID | Points | Domaine | Coût (j/p) | Risque | MVP-able | Dépendances / synergies |
|---|---|---|---|---|---|---|
| AI-GUARD | 2 | IA / sécurité | 4-6 | moyen | partiel | aucun prérequis (pas AI-NODE) ; déterministe partagé avec AI-PROMPT compté une fois |
| AI-PROMPT | 1 | IA | 2-3 | faible-moyen | partiel | aucun prérequis (ni AI-NODE ni AI-EVAL) ; porte son déterministe |
| ENG-ADMIN | 2 | génie logiciel | 4-6 | faible-moyen | partiel | renvoie aux runs SYS-OBS si retenu |
| ENG-ADR | 1 | génie logiciel | 1-2 | faible | oui | ADR moteur de workflows ; ADR du socle |
| SYS-BACKUP | 2 | systèmes | 2-3 | faible | oui | persistance ; SEC-CRYPTO pour les jetons dans les dumps |
| SYS-HEALTH | 1 | systèmes | 1-1,5 | faible | oui | aucune (ni K8S ni RELEASE n'en dépendent) |
| SYS-K8S | 3 | systèmes | 6-9 | élevé | partiel | ni SYS-HEALTH ni SYS-SECRETS ; hooks multi-instances ; SYS-RELEASE |
| SYS-OBS | 3 | systèmes | 6-8 | moyen | partiel | store unique ; alimente ENG-ADMIN et le mobile |
| SYS-RELEASE | 2 | systèmes | 4-6 | moyen | partiel | CI du socle ; cible de déploiement ; pas SYS-HEALTH |
| SYS-SECRETS | 1 | systèmes | 1-2 | faible | oui | CI proposée (non imposée) ; historique importé |

Rappel du sujet : la sélection est décidée au Plan, révisable une seule fois au MVP, puis figée. Avec M = 4, il faut au moins 8 points (D ≥ 8). La sélection décidée en compte 18 (`../selection-features.md`).
