> **Traduction** de [`adr/0024-authentication-built-by-the-team.md`](../../en/adr/0024-authentication-built-by-the-team.md). En cas d'écart, la version anglaise fait foi.

# ADR 0024 : Authentification écrite par l'équipe

- **Statut** : Accepté
- **Date** : 2026-12-21
- **Décidé** : 2026-12-08, consigné ici le 2026-12-21
- **Décideurs** : le groupe
- **Jalon** : MVP
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Le sujet exige la création et la confirmation de compte, l'authentification locale (identifiant et mot
de passe) **et** la connexion par un fournisseur d'identité externe en OpenID Connect (résumé dans
`CLAUDE.md`, « Socle commun »). OIDC dit *qui* est l'utilisateur ; OAuth 2.0 dit *ce que* le produit
peut faire pour lui chez un service. Les deux ne se mélangent pas : la connexion relève d'`identity`,
l'accès délégué de `connector` ([ADR 0011](0011-architecture-microservices-grpc.md), tableau des
services).

Le 2026-12-08, le groupe a décidé de repartir de zéro sur le code
([`mvp-update.md`](../plan/mvp-update.md), section 2). Le même jour, il a décidé que l'authentification
serait écrite par l'équipe, avec des bibliothèques éprouvées pour la cryptographie, et que la
bibliothèque Better Auth ne serait pas utilisée. Aucun ADR ne consignait ce choix jusqu'ici.

Depuis #670 (2026-12-27), les comptes, la confirmation, les règles de mot de passe et le stockage sont
dans `authkit/password`, `authkit/verification` et `authkit/storage/postgres` ; les chemins ci-dessous
sont ceux du jour où cet ADR a été écrit.

Ce qu'`identity` implémente aujourd'hui sur `main` :

| Capacité | Où l'observer |
|---|---|
| Inscription, confirmation de l'e-mail, connexion, déconnexion, vérification de session | `server/internal/identity/grpcapi/grpcapi.go:40-87` ; routes publiques `/v1/auth/register`, `confirm`, `login`, `logout`, `me` dans `server/api/openapi.yaml:110-238` |
| Mots de passe hachés en argon2id, 19 Mio, 2 passes, sel neuf | `server/internal/platform/crypto/password.go:16-37` |
| Mot de passe de 12 à 128 caractères, aucune autre règle | `server/internal/identity/app/validate.go:13-17`, `60-67` |
| Jetons de session opaques de 32 octets aléatoires ; seule leur empreinte SHA-256 est stockée | `server/internal/platform/crypto/token.go:9-23` ; `server/internal/identity/app/session.go:60-66` |
| Durée de session de 7 jours par défaut, non prolongée par l'usage | `server/internal/identity/config.go:28-29` |
| Session dans un cookie `__Host-area_session` (Secure, HttpOnly, SameSite=Lax) ou un jeton bearer | `server/internal/gateway/httpapi/session.go:18-20`, `54-55`, `137-141` |
| Même erreur et même travail de hachage pour un e-mail inconnu et un mauvais mot de passe | `server/internal/identity/app/session.go:37-58` |
| Tentatives de connexion et d'inscription limitées dans la gateway, compteurs dans Redis | `server/internal/gateway/httpapi/ratelimit.go:25-49` ; limites dans [`architecture/README.md`](../architecture/README.md), « Login and registration attempts » |
| E-mail de confirmation envoyé par SMTP ; le compte est supprimé s'il ne peut pas partir | `server/internal/identity/mail/mail.go:1` ; `server/internal/identity/app/app.go:218-231` |

Ce qui n'est **pas** construit : la connexion par un fournisseur OIDC externe (`coreos/go-oidc` est
approuvé par le contrat de code, section 6, mais absent de `server/go.mod`), la réinitialisation du mot
de passe, la suppression et l'export du compte (SEC-GDPR), et tout second facteur.
[`architecture/README.md`](../architecture/README.md) marque OIDC comme **Planned** ;
[ADR 0011](0011-architecture-microservices-grpc.md) indique « OIDC; account deletion and export » comme
manquants dans `identity`.

## Pourquoi cette décision mérite un ADR

L'authentification porte deux fonctionnalités du catalogue, SEC-AUTH et SEC-GDPR
([`fiches-sec.md`](../plan/features/fiches-sec.md)), et toute fonctionnalité de compte ultérieure en
dépend. Adopter plus tard un produit d'identité changerait le modèle de session, le schéma de base
d'`identity` et les preuves de sécurité. Un évaluateur peut demander pourquoi l'équipe n'a pas pris un
produit existant.

## Options considérées

| Option | Ce qu'elle apporterait | Pourquoi elle est écartée pour ce projet |
|---|---|---|
| **A. Fournisseur d'identité auto-hébergé** (Keycloak, Ory Kratos, Zitadel, Authentik) | Connexion, confirmation, réinitialisation, second facteur et fédération OIDC déjà écrits | Un produit de plus à faire tourner dans Compose, l'environnement de référence, puis dans Kubernetes, avec sa propre base ou son propre schéma, ses mises à jour et sa configuration ; la mémoire consommée par chaque produit est *à vérifier*. L'équipe configurerait des flux au lieu de les écrire, et SEC-AUTH se défendrait sur les entrailles d'un produit qu'aucun membre n'a écrit. Le modèle de session suivrait celui du produit, et non le cookie `__Host-` et le jeton bearer déjà inscrits au contrat |
| **B. Service hébergé** (Auth0, Clerk, ou équivalent) | Aucun code d'identité à exploiter ni à corriger | Les comptes et les empreintes de mots de passe seraient détenus par un tiers : la localisation de ces données pour SEC-GDPR et les conditions de chaque offre sont *à vérifier*. Le produit ne démarrerait plus avec Compose seul, hors ligne, et les démonstrations dépendraient d'un compte externe et des limites de son offre gratuite (*à vérifier*) |
| **C. Bibliothèque Better Auth** | Sessions, e-mail et mot de passe, OIDC, organisations, sous forme de bibliothèque | C'est une bibliothèque TypeScript ; le serveur est en Go ([ADR 0001](0001-technologie-serveur.md)). L'utiliser impose un service Node dans la pile Go, une seconde chaîne d'outils côté serveur, et une logique métier répartie sur deux langages |
| **D. Écrite par l'équipe en Go, cryptographie issue de bibliothèques** | Flux, sessions et règles écrits et compris par l'équipe | Retenue |

## Décision

**D.** L'authentification reste écrite par l'équipe dans le service `identity` : comptes locaux avec
confirmation de l'e-mail, sessions opaques et, quand elle sera construite, connexion par un fournisseur
OIDC externe. Aucune bibliothèque d'authentification ni aucun produit d'identité n'est adopté.

« Écrite par l'équipe » couvre les flux, les sessions, les règles et le stockage. Cela ne couvre pas la
cryptographie : le hachage des mots de passe utilise `golang.org/x/crypto/argon2`, l'aléa et les
empreintes viennent de la bibliothèque standard de Go, le tout via `platform/crypto` ; OIDC utilisera
`coreos/go-oidc/v3` et `golang.org/x/oauth2` (contrat de code, section 6). Une bibliothèque hors de
cette liste demande une modification du contrat.

Le modèle de données des organisations et des équipes ([ADR 0020](0020-ownership-and-teams.md)) s'inspire du modèle de Better Auth
sans adopter la bibliothèque.

## Conséquences

**Positives**

- Chaque membre peut lire tout le chemin de connexion, de la route de la gateway à la table SQL, et le
  défendre.
- Aucun produit de plus à faire tourner : `identity` utilise le PostgreSQL partagé, dans son propre
  schéma ([ADR 0004](0004-persistance-postgresql.md)), et le Redis de la gateway pour les compteurs.
- Les données de compte restent dans la base du déploiement, ce dont SEC-GDPR a besoin pour son
  inventaire.

**Négatives et coûts acceptés**

- L'équipe porte le stockage des mots de passe, la sécurité des sessions et leurs tests. Une erreur à
  cet endroit, c'est à nous de la trouver : aucun éditeur n'en publiera le correctif.
- L'équipe écrit et tient la fiche de preuve SEC-AUTH. Ses critères d'acceptation sur les cibles de
  redirection, les callbacks et l'interception du code ([`fiches-sec.md`](../plan/features/fiches-sec.md),
  SEC-AUTH) ne pourront être montrés sur la connexion qu'une fois la connexion OIDC construite.
- **Risque accepté : énumération des comptes.** L'inscription répond `auth.email_taken` sur le champ
  `/email` quand une adresse a déjà un compte (`server/internal/identity/app/app.go:280-282`,
  `server/internal/platform/apperr/apperr.go:60`). La connexion le masque ; l'inscription non. La
  limite d'inscription de la gateway ralentit un balayage mais ne l'empêche pas.
- **Risque accepté : politique de mot de passe.** La seule règle est une longueur de 12 à 128
  caractères ; aucune vérification contre les mots de passe connus pour avoir fuité.
- Chaque fonctionnalité ultérieure est construite par nous, à nos frais : connexion OIDC et lien entre
  une identité externe et un compte local, réinitialisation du mot de passe, suppression et export du
  compte (SEC-GDPR), second facteur pour le back-office ([ADR 0018](0018-back-office-separate-site.md)), équipes et rôles (ADR 0020), et
  accès assisté ([ADR 0021](0021-assisted-account-access.md)).
- L'utilisateur ne peut ni lister ni révoquer ses sessions, sauf en se déconnectant sur chaque appareil.

**Ce qu'il reste à faire**

- Construire la connexion OIDC avec Google et Microsoft, avec `state`, `nonce` et PKCE, et documenter
  comment une identité externe est liée à un compte local.
- Décider si l'inscription garde `auth.email_taken` ou répond de la même façon pour une adresse connue,
  et consigner ce choix dans la fiche de preuve SEC-AUTH.
- Réexaminer cet ADR si le coût de ces fonctionnalités n'est plus supportable avant le Final Product :
  un nouvel ADR le remplacerait alors.

## ADR liés

- [ADR 0004](0004-persistance-postgresql.md) : PostgreSQL, un schéma par service.
- [ADR 0011](0011-architecture-microservices-grpc.md) : le service `identity` et son périmètre.
- [ADR 0017](0017-service-identity-and-webhooks.md) : identité des appelants en arrière-plan, distincte
  de la connexion des utilisateurs.
- ADR 0018 (back-office), ADR 0020 (organisations et équipes), ADR 0021 (accès assisté) : fonctionnalités
  qui s'appuient sur cette décision.
