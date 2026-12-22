> **Traduction** de [`plan/features/fiches-sec.md`](../../../en/plan/features/fiches-sec.md). En cas d'écart, la version anglaise fait foi.

# Fiches des fonctionnalités SEC candidates

> **Sélection décidée le 2026-12-01** : SEC-AUTH et SEC-GDPR (responsable : raph) sont retenues (voir [`../selection-features.md`](../selection-features.md)) ; les fiches des features non retenues sont conservées comme trace de l'exploration.

> Jalon **Plan** (01/12/2026). Document de travail pour la sélection des fonctionnalités additionnelles.
> Source : `area-additional_features.pdf` (critères), `area-security_evidence.pdf` (modèle de preuve), `area-project.pdf` (jalons, règles de sélection).

## Conventions de lecture

- **Verbatim client** et **critères d'acceptation** : recopiés tels quels du PDF (anglais), sans reformulation.
- Tout le reste (besoin reformulé, emplacements, commandes, coûts, choix techniques) est une **proposition** de l'équipe, à confirmer par les ADR et la suite du travail.
- Jalons : **MVP = 14/12/2026**, **Final = 17/01/2027**. Au MVP, le sujet exige une progression observable sur au moins un tiers des points retenus.
- Les noms de chemins (`server/internal/...`), d'endpoints et de commandes sont **indicatifs** : la stack serveur est Go (ADR 0001), la persistance (PostgreSQL) est proposée, pas encore actée.
- Les esquisses de fiche de preuve sont **prévues, non encore réalisées**. Aucune n'est une preuve aujourd'hui.
- Responsable : indiqué dans chaque fiche (sélection décidée le 2026-12-01, `../selection-features.md`).

## Pourquoi regarder la sécurité (justification commune)

Le sujet demande de « choisir contre les faiblesses du groupe ». Jusqu'ici l'équipe n'a exploré que la **performance back-end** (benchmark serveur, `docs/en/server/benchmark/`). Aucune exploration de sécurité applicative n'a encore été faite. Le domaine SEC est donc celui où nous apprendrons le plus. Il oblige aussi à suivre la démarche demandée en défense : scénario d'attaque, observation, protection, vérification.

---

## SEC-AUTH : Authentication hardening (2 points)

### Verbatim client

> "Nobody must abuse our login callback, and a bot must not try passwords all night without resistance or evidence."

### Besoin reformulé (proposition)

Deux surfaces d'AREA sont à protéger :

1. **Les callbacks de redirection** : retour OIDC (connexion par fournisseur externe) et retour OAuth 2.0 (abonnement à un Service), sur le web **et** sur Android. Ce qui est en jeu : le compte local et les jetons délégués des Services.
2. **Les endpoints d'identifiants** : inscription, connexion locale, et probablement confirmation de compte et réinitialisation du mot de passe. Ce qui est en jeu : les comptes des utilisateurs, attaqués par force brute ou bourrage d'identifiants.

Mécanismes envisagés : allowlist exacte des `redirect_uri`, `state` à usage unique lié à la session, PKCE (S256) sur web et mobile, `nonce` OIDC, limitation de débit par adresse IP et par identifiant, journal des tentatives refusées.

### Critères d'acceptation (verbatim)

1. Accepted redirect targets follow an exact allowlist, documented with who controls it, and a close but invalid target is rejected.
2. An unsolicited or replayed callback is rejected, and the group explains what distinguishes the second attempt.
3. Authorization code interception is mitigated, and the group explains the mechanism and its limits rather than naming it.
4. The same protections are demonstrated on the mobile login, not only in the browser.
5. Registration and authentication are rate limited with documented limits.
6. Exceeding a limit returns the dedicated HTTP status and a retry signal, observed by replaying the attack loop used before the limit existed.
7. A legitimate user is never locked out permanently, and the recovery behavior is stated.
8. Limited attempts are recorded with address and time but never with passwords, and at least two indicators of such an attack are documented.

### Observabilité prévue

| # | Où et comment on l'observe (proposition) | Jalon |
|---|---|---|
| 1 | Allowlist dans la configuration serveur (variable d'env. documentée dans `.env.example`) et dans `docs/fr/security/sec-auth.md` avec son propriétaire. Test Go : `redirect_uri=https://app.example.com.evil.tld/cb` → `400`. Démo `curl`. | MVP |
| 2 | Test : callback sans `state` → refus. Même `state` rejoué une 2ᵉ fois → refus (état consommé et supprimé côté serveur). Explication écrite. | MVP |
| 3 | PKCE S256 : `code_verifier` gardé côté client, `code_challenge` envoyé. Test : échange d'un code intercepté sans le bon verifier → refus. Limites documentées (appareil compromis, schéma d'URL custom détourné sur Android). | Final |
| 4 | Parcours Android : redirection par Custom Tabs, App Link ou schéma, PKCE. Démo sur appareil ou émulateur + capture des refus côté serveur. | Final |
| 5 | Middleware de limitation sur `POST /auth/register` et `POST /auth/login`. Limites chiffrées dans la doc et l'OpenAPI. | MVP |
| 6 | Script `scripts/attack/bruteforce-login.sh` (boucle `curl`) lancé avant/après : `429 Too Many Requests` + en-tête `Retry-After`. Réponse `429` décrite dans l'OpenAPI. | MVP (script), Final (avant/après documenté) |
| 7 | Fenêtre glissante qui expire (pas de verrouillage définitif). Test : après expiration de `Retry-After`, la connexion légitime réussit. Comportement de récupération écrit. | MVP |
| 8 | Log structuré `auth.rate_limited` {ip, horodatage, identifiant éventuellement haché, jamais le mot de passe}. Test qui vérifie l'absence du mot de passe dans les logs. 2 indicateurs documentés (ex. N refus/min depuis une IP, beaucoup d'identifiants distincts depuis une IP). | Final |

### Esquisse de fiche de preuve (prévue, non encore réalisée)

- **Feature / claim** : SEC-AUTH. Un attaquant ne peut ni détourner le callback de connexion ni tester des mots de passe sans limite et sans laisser de traces.
- **Scénario d'attaque** : (a) un attaquant non authentifié forge un lien d'autorisation avec un `redirect_uri` proche du légitime pour voler le code ; (b) un bot lance une boucle de connexions contre un compte connu. Impact sans protection : prise de compte, vol des jetons de Services.
- **Reproduction prévue** : `scripts/attack/bruteforce-login.sh` ; `curl` sur l'endpoint d'autorisation avec un `redirect_uri` modifié ; rejeu d'une URL de callback capturée ; tests Go `go test ./internal/auth/...`.
- **Observation attendue** : avant la protection, la boucle obtient `401` sans fin. Après, `429` + `Retry-After`, `400` sur la cible invalide, refus du callback rejoué, lignes de log nettoyées.
- **Protection (emplacement prévu)** : `server/internal/auth/` (allowlist, state, PKCE, nonce), middleware de limitation `server/internal/http/middleware/ratelimit.go`, côté Android le module de connexion.
- **Vérification** : rejouer le même script sur le produit protégé et comparer les sorties datées.
- **Limites (à préciser)** : limitation par IP contournable par un botnet distribué ; état de limitation en mémoire perdu au redémarrage si non persisté ; PKCE ne protège pas un appareil compromis.

### Dépendances et synergies

- S'appuie sur le socle commun (OIDC + OAuth 2.0 doivent exister) : pas de dépendance catalogue.
- **SEC-THREAT** : la chaîne d'attaque peut commencer par l'accès initial au compte, et les indicateurs du critère 8 peuvent compter comme indicateurs de détection SEC-THREAT.
- **SYS-OBS** (si retenu) : les compteurs de refus peuvent être exposés comme métriques.

### Coût, risque, faisabilité

- **Coût estimé** : 4 à 6 jours-personne (web + mobile + tests + doc).
- **Risque : moyen**. Le critère 4 (mobile) dépend du framework Android, encore non choisi, et des redirections propres à Android. Le reste est bien documenté (RFC 6749, 7636, 9700).
- **Faisabilité MVP : partielle**. Critères 1, 2, 5, 6, 7 observables au 14/12 sur le web ; 3, 4, 8 au Final.

### Justification pédagogique

C'est la porte d'entrée la plus exposée du produit. Elle force à comprendre réellement OAuth 2.0 / OIDC (state, PKCE, nonce) au lieu d'utiliser une bibliothèque en boîte noire, sur deux clients. C'est exactement ce que demande la défense : « explain the mechanism and its limits rather than naming it ».

**Responsable** : raph (gigabyteZ390).

---

## SEC-CRYPTO : Encryption at rest (2 points)

### Verbatim client

> "Assume an attacker obtains the database. Limit what the dump reveals."

### Besoin reformulé (proposition)

Le serveur d'AREA stocke les **jetons délégués** (access/refresh tokens OAuth 2.0) dont les hooks ont besoin pour agir sans client ouvert. Une fuite de la base (dump, sauvegarde volée) donnerait à l'attaquant un accès direct aux comptes tiers de tous les utilisateurs. On veut qu'un dump PostgreSQL ne montre que du chiffré authentifié pour ces jetons, que la clé soit fournie au serveur par l'environnement, et qu'un jeton altéré soit refusé.

Proposition technique : AES-256-GCM (`crypto/cipher` de la bibliothèque standard Go) avec nonce aléatoire par valeur, identifiant de clé (`key_id`) stocké avec le chiffré pour permettre la rotation, clé injectée par variable d'environnement ou secret Docker Compose. Les mots de passe sont déjà hachés (argon2id/bcrypt, socle commun) et ne sont pas concernés par le chiffrement.

### Critères d'acceptation (verbatim)

1. The group shows what a database dump exposed before encryption and identifies the sensitive data.
2. Third party tokens are encrypted at rest with an authenticated cipher, and the evaluator reads ciphertext in the database.
3. The key lives outside the source, the repository and the database, and its provisioning is documented.
4. No token, in clear or encrypted, appears in the logs of a full AREA run.
5. Key rotation is documented, including what happens to data encrypted with the previous key.
6. A tampered token is detected and refused when the evaluator alters one byte.

### Observabilité prévue

| # | Où et comment on l'observe (proposition) | Jalon |
|---|---|---|
| 1 | Dump `pg_dump` daté, **nettoyé** (faux jetons d'un compte de test) avant chiffrement, et liste des données sensibles dans `docs/fr/security/sec-crypto.md`. | MVP |
| 2 | `docker compose exec db psql -c "select key_id, encode(token_ct,'base64') from service_tokens limit 1"` montre du chiffré. Tests unitaires du module de chiffrement. | MVP |
| 3 | Clé dans `AREA_TOKEN_KEY` (ou secret Compose), placeholder inoffensif dans `.env.example`, procédure de génération (`openssl rand -base64 32`) documentée. Test : le serveur refuse de démarrer sans clé valide. | MVP |
| 4 | Exécution d'un AREA complet, puis `docker compose logs server \| grep -E "<motif de jeton>"` → aucun résultat. Test automatisé qui capture les logs d'un run. | Final |
| 5 | Doc de rotation : nouvelle clé active pour l'écriture, ancienne gardée en lecture, commande de re-chiffrement `area-cli rotate-keys`, puis retrait de l'ancienne. Démo du re-chiffrement. | Final |
| 6 | `update service_tokens set token_ct = overlay(...)` sur un octet, puis déclenchement du hook → échec d'authentification GCM, jeton refusé, erreur journalisée sans le jeton. Test Go dédié. | MVP |

### Esquisse de fiche de preuve (prévue, non encore réalisée)

- **Feature / claim** : SEC-CRYPTO. Un dump de la base ne révèle aucun jeton tiers utilisable, et une altération est détectée.
- **Scénario d'attaque** : l'attaquant a obtenu une copie de la base (accès au volume, sauvegarde, injection SQL en lecture). Cible : `service_tokens`. Action : lire les jetons et les réutiliser chez le Service, ou en modifier un. Impact sans protection : accès à tous les comptes tiers liés.
- **Reproduction prévue** : `scripts/attack/dump-tokens.sh` (pg_dump + grep), puis requête SQL d'altération d'un octet et déclenchement du workflow.
- **Observation attendue** : avant, jetons lisibles dans le dump. Après, chiffré base64 illisible ; altération → refus + log `token.decrypt_failed` sans valeur.
- **Protection (emplacement prévu)** : `server/internal/crypto/` (seal/open AES-GCM, gestion des `key_id`), utilisé uniquement par le dépôt de jetons `server/internal/store/tokens.go`. Filtrage des logs (type `Secret` qui se masque en `[REDACTED]`).
- **Vérification** : relancer le même dump et la même altération, comparer.
- **Limites (à préciser)** : un attaquant qui contrôle le serveur en cours d'exécution lit la clé en mémoire ; la clé dans une variable d'environnement est visible par `docker inspect` pour qui a accès à l'hôte ; les autres données personnelles (e-mail, workflows) restent en clair sauf décision contraire.

### Dépendances et synergies

- **SYS-BACKUP** (si retenu) : le critère « Third party tokens in backups are encrypted, or the documentation states what protects them » est satisfait directement, puisque la sauvegarde contient le chiffré et pas la clé.
- **SYS-SECRETS** (si retenu) : même discipline sur la clé (`.env.example`, scan de secrets).
- **SEC-GDPR** : la destruction de la clé ou du chiffré sert à la suppression des jetons délégués.
- **SEC-THREAT** : protège l'étape « exfiltration / collecte d'identifiants » de la chaîne.

### Coût, risque, faisabilité

- **Coût estimé** : 3 à 4 jours-personne.
- **Risque : faible**. La bibliothèque standard Go suffit, le périmètre se limite à une table. Point d'attention : la rotation (critère 5) et le test sur les logs (critère 4).
- **Faisabilité MVP : oui en grande partie**. Critères 1, 2, 3, 6 observables au 14/12 si le chiffrement est posé dès la création de la table des jetons ; 4 et 5 au Final.

### Justification pédagogique

Coût faible pour un apprentissage réel : chiffrement authentifié, gestion et rotation de clé, discipline sur les logs. Le faire **dès le début** coûte moins cher que de migrer des jetons en clair plus tard.

**Responsable** : Non retenue (2026-12-01).

---

## SEC-DEPS : Dependency scanning (1 point)

### Verbatim client

> "Show that vulnerable dependencies become visible and actionable."

### Besoin reformulé (proposition)

Trois bases de code ont des dépendances : le serveur Go, le client web (npm), le client Android (Gradle ou celui du framework retenu). On veut un scan automatique sur chaque PR dans GitHub Actions (`Chezrush/AREA`), un seuil qui bloque le merge, un rapport consultable, un registre des exceptions acceptées, et une veille sur les nouvelles vulnérabilités.

Outils envisagés (à comparer) : `govulncheck` (Go, n'alerte que sur le code réellement appelé), `npm audit` / OSV-Scanner (web), OSV-Scanner ou Trivy (lockfiles Android et image Docker), Dependabot alerts pour la veille.

### Critères d'acceptation (verbatim)

1. Dependency vulnerability scanning runs automatically on every contribution across the server and both clients, through a pipeline, a commit hook or a scheduled job.
2. A stated severity threshold blocks contributions, shown in the automation history or provoked live with a known vulnerable dependency.
3. The current report is reachable, and the group explains its most severe open finding.
4. Accepted findings record rationale and compensating measures.
5. The group explains how a newly disclosed vulnerability reaches its attention.

### Observabilité prévue

| # | Où et comment on l'observe (proposition) | Jalon |
|---|---|---|
| 1 | Job `deps-scan` dans `.github/workflows/ci.yml` avec trois étapes (server, web, mobile), visible sur chaque PR. | MVP (server + web), Final (mobile) |
| 2 | Seuil indiqué dans `docs/fr/security/sec-deps.md` (proposition : `HIGH` et au-dessus bloquent). PR de démonstration qui ajoute une version vulnérable connue → check rouge dans l'historique Actions. Check marqué requis sur `main` (à faire par Chezrush). | MVP |
| 3 | Rapport SARIF/JSON en artefact de la CI et/ou onglet Security GitHub. Explication écrite de la faille ouverte la plus grave. | Final |
| 4 | Fichier d'exceptions versionné (ex. `osv-scanner.toml` / `.trivyignore`) : identifiant, justification, mesure compensatoire, date de réexamen. | Final |
| 5 | Dependabot alerts + scan planifié hebdomadaire (`schedule:` cron) sur `main` qui ouvre une issue ; processus écrit (qui trie, sous quel délai). | MVP |

### Esquisse de fiche de preuve (prévue, non encore réalisée)

SEC-DEPS est surtout une preuve de processus. Le format du modèle s'applique quand même :

- **Feature / claim** : SEC-DEPS. Une dépendance vulnérable au-dessus du seuil ne peut pas entrer sur `main` sans décision tracée.
- **Scénario d'attaque** : un contributeur (ou une mise à jour automatique) introduit une bibliothèque qui a une CVE connue. Cible : le serveur et les clients en production. Impact sans protection : exploitation d'une faille publique.
- **Reproduction prévue** : branche `test/deps-vulnerable` qui épingle une version vulnérable connue (à choisir) ; ouverture d'une PR.
- **Observation attendue** : check `deps-scan` rouge avec l'identifiant CVE/GHSA, merge bloqué.
- **Protection (emplacement prévu)** : `.github/workflows/ci.yml`, configuration des scanners, protection de branche.
- **Vérification** : retrait de la version vulnérable → check vert.
- **Limites (à préciser)** : vulnérabilités pas encore publiées (0-day) ; faux positifs ; une dépendance malveillante sans CVE n'est pas détectée ; dépend de la qualité des bases de vulnérabilités.

### Dépendances et synergies

- S'appuie sur la **CI** exigée au MVP (lint, tests, build sur chaque contribution) : ajouter un job coûte peu.
- **SYS-RELEASE** / **SYS-SECRETS** (si retenus) : même pipeline.
- **SEC-THREAT** : couvre l'entrée « supply chain » du modèle de menace.

### Coût, risque, faisabilité

- **Coût estimé** : 1,5 à 2,5 jours-personne.
- **Risque : faible**. Outils matures. Point d'attention : couverture du client Android selon le framework, et seuil trop strict qui bloque la CI pour des failles non exploitables (d'où le registre d'exceptions).
- **Faisabilité MVP : oui** pour serveur + web ; mobile dès que son projet existe.

### Justification pédagogique

Petit point (1), mais il apprend à l'équipe à **trier** une vulnérabilité (est-elle atteignable ? quelle mesure compensatoire ?) au lieu de subir un rapport. Sa mise en place est presque gratuite puisque la CI est obligatoire.

**Responsable** : Non retenue (2026-12-01).

---

## SEC-GDPR : Personal data compliance (2 points)

### Verbatim client

> "A user must be able to know what personal data we hold, export it and have it deleted without a developer."

### Besoin reformulé (proposition)

AREA détient : e-mail et nom du compte, empreinte du mot de passe, identités externes OIDC liées, jetons délégués des Services, workflows et leurs paramètres (qui peuvent contenir des données personnelles), historique d'exécution (entrées/sorties des nœuds : sujets d'e-mails, noms de fichiers…), journaux techniques (IP). Il faut :

- un **inventaire** versionné (donnée → finalité → emplacement → durée de conservation) ;
- un écran web « Mes données » : export JSON + suppression de compte en libre-service ;
- une suppression qui purge la base et **révoque** les jetons chez les Services (endpoint de révocation OAuth quand il existe), puis les détruit ;
- une purge automatique de l'historique d'exécution ;
- une politique écrite pour les sauvegardes.

### Critères d'acceptation (verbatim)

1. A committed data inventory maps personal data to purpose, storage location and retention.
2. An authenticated user exports their data from the web client in a machine readable file.
3. Account deletion leaves no personal data in the database beyond what is documented as deliberately kept, with its justification.
4. Account deletion revokes or destroys delegated third party tokens.
5. Retention of execution records is stated and technically enforced.
6. What deletion means for backups is documented: rewritten, expired within a stated delay, or replayed on restore.

### Observabilité prévue

| # | Où et comment on l'observe (proposition) | Jalon |
|---|---|---|
| 1 | `docs/fr/security/data-inventory.md`, tenu à jour avec le schéma (revue à chaque migration). | MVP (première version), Final (complète) |
| 2 | Écran web « Mes données » → `GET /me/export` (décrit dans l'OpenAPI) → fichier JSON téléchargé. Libellés traduits, écran accessible. | Final |
| 3 | `DELETE /me` + script `scripts/gdpr/check-deleted.sql` qui recherche l'id/e-mail de l'utilisateur dans toutes les tables → aucune ligne hors exceptions documentées. Test d'intégration. | Final |
| 4 | Log nettoyé de l'appel de révocation par Service + absence de ligne dans `service_tokens`. Test avec un faux Service. | Final |
| 5 | Durée indiquée (proposition : 30 jours) ; job planifié de purge côté serveur ; test qui insère un run ancien et vérifie sa suppression. | MVP (job), Final (doc + démo) |
| 6 | Section « Sauvegardes » de l'inventaire : choix proposé « expirées dans un délai indiqué » (rotation des sauvegardes) ou « rejouées à la restauration » (journal des suppressions réappliqué). | Final |

### Esquisse de fiche de preuve (prévue, non encore réalisée)

SEC-GDPR est surtout une exigence de conformité. On garde quand même la forme du modèle :

- **Feature / claim** : SEC-GDPR. Après suppression de son compte, il ne reste aucune donnée personnelle de l'utilisateur en base hors exceptions justifiées, et ses jetons délégués sont inutilisables.
- **Scénario** : un utilisateur supprime son compte. Plus tard, quelqu'un qui a accès à la base, ou le produit lui-même via un hook resté actif, retrouve ou utilise ses données. Ce qui est en jeu : données personnelles, jetons.
- **Reproduction prévue** : créer un compte de test, lier un Service, exécuter un AREA, `DELETE /me`, lancer `check-deleted.sql`, puis tenter d'utiliser l'ancien jeton chez le Service.
- **Observation attendue** : 0 ligne trouvée ; le Service répond « token révoqué » ; aucun hook ne s'exécute.
- **Protection (emplacement prévu)** : `server/internal/account/delete.go` (transaction de suppression en cascade + révocation), `server/internal/jobs/retention.go`.
- **Vérification** : rejouer sur une base peuplée, comparer avant/après.
- **Limites (à préciser)** : certains Services n'ont pas d'endpoint de révocation (destruction locale seulement) ; les données déjà envoyées aux Services tiers par les REActions sont hors de notre contrôle ; les sauvegardes conservent les données jusqu'à leur expiration.

### Dépendances et synergies

- **SYS-BACKUP** : le critère 6 dépend de la politique de sauvegarde. Sans SYS-BACKUP, on documente l'absence de sauvegarde ou la politique prévue.
- **SYS-OBS** : la purge s'applique au même stockage des runs que SYS-OBS. Attention, SYS-OBS demande que « Finished runs are never rewritten » : la suppression n'est pas une réécriture, mais il faut l'expliquer.
- **SEC-CRYPTO** : détruire le chiffré (ou une clé par utilisateur) rend les jetons inutilisables, y compris dans les sauvegardes.
- **ENG-TEMPLATES** (si retenu) : l'export de données ne doit pas contenir de jetons, comme l'export d'un modèle.

### Coût, risque, faisabilité

- **Coût estimé** : 4 à 5 jours-personne.
- **Risque : moyen**. La suppression complète touche toutes les tables (risque d'oubli quand le schéma évolue), la révocation dépend de chaque Service, et le critère sur les sauvegardes dépend d'autres choix.
- **Faisabilité MVP : partielle**. Inventaire et job de rétention observables au 14/12 ; export, suppression et révocation au Final.

### Justification pédagogique

Oblige l'équipe à **connaître son propre modèle de données** sous l'angle de la vie privée. Cela rejoint directement le livrable « modèle de persistance ». Domaine totalement nouveau pour nous.

**Responsable** : raph (gigabyteZ390).

---

## SEC-SSRF : SSRF protection (2 points)

### Verbatim client

> "User controlled outbound requests must not reach internal targets."

### Besoin reformulé (proposition)

Dans AREA, l'utilisateur fournit des adresses que le **serveur** va appeler : par exemple une REAction « Requête HTTP / webhook sortant » ou une Action « nouveau flux RSS/URL » (connecteurs **proposés**, à confirmer dans le catalogue de Services). Sans contrôle, un utilisateur peut faire appeler par le serveur `http://db:5432`, `http://localhost:8080/admin`, ou `169.254.169.254` (métadonnées cloud). Il faut un client HTTP sortant unique, durci, utilisé par tous les nœuds qui prennent une URL utilisateur.

Proposition technique (Go) : `http.Transport` avec `net.Dialer.Control` qui vérifie l'IP **effectivement connectée** (contre le DNS rebinding), `CheckRedirect` qui revalide ou refuse, schémas `https` (et `http` selon décision), `Timeout` et `io.LimitReader`.

### Critères d'acceptation (verbatim)

1. Before the protection exists, the group demonstrates the attack against a target it controls and states the potential impact.
2. User supplied addresses in private, loopback and reserved ranges are rejected, and the evaluator tries at least three.
3. A target resolving differently at check time and at connection time is blocked, and the mechanism and its limits are documented.
4. Redirects are not followed, or are revalidated with the same rules, and the choice is documented.
5. Accepted schemes follow a documented allowlist.
6. A blocked call leaves a record an operator can inspect.
7. Outbound calls are bounded by a stated timeout and maximum response size, and the evaluator sees a slow or oversized target stopped.

### Observabilité prévue

| # | Où et comment on l'observe (proposition) | Jalon |
|---|---|---|
| 1 | Conteneur cible `ssrf-target` (service interne du Compose, profil `security`) ; workflow qui l'atteint avant protection ; capture datée + impact écrit. **À faire avant d'écrire la protection.** | MVP |
| 2 | Tests table-driven Go (`127.0.0.1`, `10.0.0.1`, `192.168.1.1`, `169.254.169.254`, `[::1]`, `0.0.0.0`, formes décimales/octales) ; démo depuis le builder : l'enregistrement ou l'exécution est refusé. | MVP |
| 3 | Domaine de test qui alterne IP publique/privée (ou résolveur de test dans le Compose) ; contrôle dans `Dialer.Control` sur l'IP finale ; test. Mécanisme et limites dans `docs/fr/security/sec-ssrf.md`. | Final |
| 4 | Cible qui renvoie `302 → http://ssrf-target` ; refus observé ; choix documenté. | Final |
| 5 | Allowlist de schémas en config + doc ; `file://`, `gopher://`, `ftp://` refusés (test). | MVP |
| 6 | Log structuré `outbound.blocked` {workflow, nœud, cible normalisée, raison, horodatage} + statut du run visible dans l'historique. | MVP |
| 7 | Cibles de test `slow` (répond après 60 s) et `huge` (flux infini) ; arrêt observé à la limite indiquée (proposition : 10 s, 1 Mio). | Final |

### Esquisse de fiche de preuve (prévue, non encore réalisée)

- **Feature / claim** : SEC-SSRF. Une URL fournie par un utilisateur ne permet pas au serveur d'atteindre une cible interne.
- **Scénario d'attaque** : un utilisateur authentifié normal crée un workflow avec une REAction HTTP vers `http://ssrf-target/secret` (ou `http://db:5432`). Cible : services internes du réseau Compose, métadonnées cloud. Impact sans protection : lecture de données internes, scan du réseau interne, appel d'interfaces d'administration.
- **Reproduction prévue** : `scripts/attack/ssrf.sh` qui crée le workflow via l'API et le déclenche ; tests `go test ./internal/outbound/...`.
- **Observation attendue** : avant, le contenu de `ssrf-target` remonte dans la sortie du nœud. Après, nœud en échec avec raison `blocked_private_address`, ligne `outbound.blocked` dans les logs.
- **Protection (emplacement prévu)** : `server/internal/outbound/` (client HTTP unique imposé à tous les connecteurs qui prennent une URL utilisateur), validation aussi à l'enregistrement du workflow.
- **Vérification** : même script, même cible, sortie comparée.
- **Limites (à préciser)** : ne couvre que les appels qui passent par ce client (un connecteur qui créerait son propre `http.Client` contournerait la protection : règle de revue + test ou lint) ; IPv6 et encodages exotiques à tester ; les requêtes vers des cibles publiques légitimes restent possibles (abus envers des tiers).

### Dépendances et synergies

- **Dépendance forte (proposition de catalogue)** : il faut au moins un nœud qui accepte une URL utilisateur. Sans lui, SEC-SSRF n'a pas d'objet et ne doit pas être retenu.
- **SEC-THREAT** : le modèle doit couvrir « workflow execution and outbound calls ». SSRF en fournit la mitigation principale et une chaîne d'attaque crédible.
- **ENG-RETRY / pannes** : timeout et taille max servent aussi l'exigence « un Service tiers lent ne bloque pas le reste ».

### Coût, risque, faisabilité

- **Coût estimé** : 3 à 5 jours-personne.
- **Risque : moyen**. Le critère 3 (DNS rebinding) est subtil et demande un environnement de test reproductible ; il faut aussi garantir que tous les connecteurs passent par le client durci.
- **Faisabilité MVP : partielle**. Critères 1, 2, 5, 6 au 14/12 si le nœud HTTP existe ; 3, 4, 7 au Final.

### Justification pédagogique

L'attaque la plus spécifique à un produit d'automatisation : AREA **est** un moteur qui fait des requêtes sortantes pour le compte d'utilisateurs. Elle apprend le fonctionnement réseau en dessous (résolution DNS, connexion TCP, redirections), que l'équipe n'a encore jamais regardé sous l'angle de l'attaque.

**Responsable** : Non retenue (2026-12-01).

---

## SEC-THREAT : Threat modeling (3 points)

### Verbatim client

> "Explain a credible attack chain, what we would observe, and what stops it."

### Besoin reformulé (proposition)

Produire un modèle de menace d'AREA entier, pas seulement de la connexion : actifs (comptes, jetons délégués, clé de chiffrement, workflows, historique), points d'entrée (API REST, callbacks OAuth/OIDC, webhooks entrants des Services, nœuds sortants, client mobile), frontières de confiance (Internet ↔ serveur, serveur ↔ Services tiers, serveur ↔ base, moteur ↔ données issues des Services). Méthode proposée : **STRIDE** sur un diagramme de flux de données (DFD). Chaîne d'attaque décrite avec **MITRE ATT&CK** (tactiques/techniques nommées). Exemple de chaîne candidate (proposition) : bourrage d'identifiants → prise de compte → workflow HTTP malveillant (SSRF) → collecte de données internes → exfiltration via une REAction.

### Critères d'acceptation (verbatim)

1. A threat model covers workflow execution and outbound calls, not only login, with a stated method naming assets, entry points and trust boundaries.
2. One plausible attack chain is documented step by step, from initial access to impact, in the vocabulary of a recognized attack framework.
3. Each step states its mitigation and whether it is implemented today.
4. Each step identifies at least one detection opportunity: what an operator sees, and where.
5. The group plays the whole chain against its controlled environment and keeps evidence of each step.
6. At least two detection indicators are implemented, and replaying the chain raises them where documented.

### Observabilité prévue

| # | Où et comment on l'observe (proposition) | Jalon |
|---|---|---|
| 1 | `docs/fr/security/threat-model.md` + DFD (Mermaid) ; tableau STRIDE par frontière, incluant moteur d'exécution et appels sortants. | MVP (v1), Final (révisé) |
| 2 | Section « Chaîne d'attaque » : une étape par ligne, technique ATT&CK (ID + nom). | MVP |
| 3 | Colonne « Mitigation / implémentée aujourd'hui ? (oui/non/partiel, lien vers code ou fiche SEC) », mise à jour à chaque jalon. | MVP puis Final |
| 4 | Colonne « Détection : ce que voit l'opérateur, où (log X, métrique Y, écran Z) ». | MVP |
| 5 | Script `scripts/attack/chain.sh` qui joue la chaîne sur le Compose local ; dossier `docs/en/security/evidence/threat-chain/` (sorties nettoyées, horodatées, une par étape). | Final |
| 6 | Deux indicateurs codés (proposition : pic de `auth.rate_limited` ; `outbound.blocked` sur un même compte) ; rejeu de la chaîne → les deux apparaissent aux emplacements documentés. | Final |

### Esquisse de fiche de preuve (prévue, non encore réalisée)

- **Feature / claim** : SEC-THREAT. La chaîne documentée est jouable sur notre environnement, chaque étape est stoppée ou détectée là où le document l'indique.
- **Scénario d'attaque** : l'attaquant externe part d'Internet sans compte ; cible finale : jetons délégués / données internes ; actions : étapes de la chaîne ci-dessus ; impact sans protection : compromission des comptes tiers des utilisateurs.
- **Reproduction prévue** : `scripts/attack/chain.sh` (enchaîne les scripts SEC-AUTH, SEC-SSRF, etc.) contre `docker compose --profile security up`.
- **Observation attendue** : pour chaque étape, réponse du serveur + ligne de log / indicateur correspondant, conservés dans `evidence/`.
- **Protection (emplacement prévu)** : renvois vers les protections propres à chaque étape (fiches SEC-AUTH, SEC-SSRF, SEC-CRYPTO…).
- **Vérification** : rejeu complet, comparaison des preuves avant/après mitigation.
- **Limites (à préciser)** : une seule chaîne jouée ; menaces internes (administrateur de l'hôte) et Services tiers compromis traités seulement sur papier ; le modèle vieillit si on ne le révise pas.

### Dépendances et synergies

- **Cadre des autres SEC** : sert de fil conducteur. Chaque fiche SEC-* retenue devient la mitigation d'une étape, ce qui rend la défense cohérente.
- **SEC-AUTH** (accès initial, indicateur n°1), **SEC-SSRF** (découverte/collecte), **SEC-CRYPTO** (collecte d'identifiants), **SEC-DEPS** (supply chain).
- **SYS-OBS** (si retenu) : les indicateurs peuvent être exposés en métriques et visibles sur le tableau de bord.
- Sans SEC-AUTH ni SEC-SSRF, il faut implémenter des mitigations et des indicateurs propres à SEC-THREAT, donc un coût plus élevé.

### Coût, risque, faisabilité

- **Coût estimé** : 5 à 8 jours-personne (modèle + script de chaîne + 2 indicateurs + preuves), moins si SEC-AUTH et SEC-SSRF sont retenus (réutilisation).
- **Risque : élevé**. Catégorie 3 : le critère 5 demande de jouer **toute** la chaîne et de garder des preuves par étape ; les étapes dépendent de fonctionnalités livrées tard ; il faut maîtriser ATT&CK, que personne ne connaît encore.
- **Faisabilité MVP : partielle**. Critères 1 à 4 (document) observables au 14/12 ; 5 et 6 au Final.

### Justification pédagogique

C'est la fonctionnalité la plus éloignée de notre expérience : elle oblige à raisonner comme un attaquant sur **tout** le produit, et à relier conception, détection et exploitation. Elle structure aussi les autres choix SEC et prépare directement la défense individuelle (« explain a credible attack chain »).

**Responsable** : Non retenue (2026-12-01).

---

## Tableau récapitulatif

| ID | Points | Coût estimé (j-p) | Risque | MVP-able | Dépendances / synergies principales |
|---|---|---|---|---|---|
| SEC-AUTH | 2 | 4 à 6 | Moyen (mobile) | Partiel (1, 2, 5, 6, 7) | Socle OIDC/OAuth ; nourrit SEC-THREAT ; SYS-OBS |
| SEC-CRYPTO | 2 | 3 à 4 | Faible | Oui en grande partie (1, 2, 3, 6) | SYS-BACKUP (tokens chiffrés dans les sauvegardes) ; SYS-SECRETS ; SEC-GDPR |
| SEC-DEPS | 1 | 1,5 à 2,5 | Faible | Oui (server + web) | CI GitHub Actions obligatoire ; SEC-THREAT (supply chain) |
| SEC-GDPR | 2 | 4 à 5 | Moyen | Partiel (1, 5) | SYS-BACKUP (critère 6) ; SYS-OBS (rétention des runs) ; SEC-CRYPTO |
| SEC-SSRF | 2 | 3 à 5 | Moyen (rebinding) | Partiel (1, 2, 5, 6) | **Exige un nœud à URL utilisateur** ; SEC-THREAT ; gestion des pannes |
| SEC-THREAT | 3 | 5 à 8 | Élevé | Partiel (1 à 4, doc) | Cadre des autres SEC ; réutilise SEC-AUTH / SEC-SSRF ; SYS-OBS |
| **Total si tout retenu** | **12** | **20,5 à 30,5** | | | |

Rappel du sujet : une fonctionnalité ne compte que si **tous** ses critères sont observables ; D ≥ 8 pour M = 4 ; progression observable sur au moins un tiers des points retenus au MVP.
