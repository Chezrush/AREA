> **Traduction** de [`adr/0018-back-office-separate-site.md`](../../en/adr/0018-back-office-separate-site.md). En cas d'écart, la version anglaise fait foi.

# ADR 0018 : Back-office sur un site séparé

- **Statut** : Accepté
- **Date** : 2026-12-19
- **Décideurs** : le groupe
- **Jalon** : après le MVP (rien du back-office n'est construit)
- **Remplace** : -
- **Remplacé par** : -

## Contexte

L'équipe doit exploiter le produit une fois qu'il sert de vrais utilisateurs : retrouver un compte, mettre
en pause un workflow qui boucle, répondre à une demande RGPD, déclarer un incident, envoyer une
notification à tous. Aujourd'hui, les seuls outils sont `psql`, Grafana et GlitchTip. La passation du
design (`design/back-office/`, 2026-12-20) dessine un back-office complet sur sa propre adresse
(`admin.area.example` dans les maquettes) : connexion avec un compte AREA, une seconde étape avec un code
à 6 chiffres ou une clé de sécurité, une page pour un compte sans rôle, une variante staging, six rôles
avec une matrice des permissions, une file d'approbations en attente et un journal d'audit.

Ce que le dépôt offre aujourd'hui :

- `identity` stocke `users`, `email_confirmations` et `sessions` (`server/internal/identity/store/migrations/`).
  Il n'y a ni rôle, ni second facteur, ni liste de cibles de redirection : une URL de confirmation
  (`IDENTITY_CONFIRMATION_URL`) et une page après OAuth (`GATEWAY_SERVICES_PAGE_URL`). Une session dure
  168 heures par défaut (`IDENTITY_SESSION_TTL`).
- `gateway` place la session dans le cookie `__Host-area_session`, lié à l'hôte qui l'a posé
  (`server/internal/gateway/httpapi/session.go`). Le jeton interne ne nomme que l'utilisateur (`sub`),
  sans rôle (`server/internal/platform/authtoken/token.go`).
- Traefik route par chemin seulement : `/api` et `/hooks` vers `gateway`, tout le reste vers `web`
  (`deploy/traefik/dynamic.yml`). En déploiement, le proxy de l'hôte envoie `AREA_HOST` au proxy du projet
  (`compose.prod.yaml`). Staging et production sont deux projets Compose avec leurs propres bases, et
  font tourner les mêmes octets d'image ([ADR 0008](0008-image-publication-and-deployment.md)).
- `web` est servi par nginx avec une seule CSP stricte (`web/nginx/security-headers.conf`).

## Pourquoi cette décision mérite un ADR

Elle ajoute un client à l'invariant 1 du [contrat de code](../CODE_CONTRACT.md), un conteneur, un hôte et
une nouvelle catégorie d'utilisateurs qui ont des pouvoirs sur les données des autres. Elle est difficile
à défaire une fois les routes et les rôles en place.

## Options considérées

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **A. Une section du client web réservée par rôle** | Pas de nouveau conteneur ; un seul build | Le code d'administration et le nom des routes partent chez chaque utilisateur. Toute XSS dans `web` et tout cookie `__Host-area_session` volé atteignent les écrans d'administration. La session utilisateur de 168 heures est bien trop longue pour l'équipe. La CSP de `web` doit s'assouplir pour les deux |
| **B. Un service séparé avec sa propre API** | Séparation nette | Casse l'invariant 2 (seuls Traefik et `gateway` sont exposés). L'invariant 4 interdit de lire les autres schémas, donc il appelle de toute façon chaque service en gRPC, et doit refaire la vérification de session, les limites de débit, la validation OpenAPI et la signature des jetons que `gateway` fait déjà (seul `gateway` détient la clé privée) |
| **C. Pas de back-office** (`psql`, Grafana, scripts) | Rien à construire | Chaque opérateur a besoin de l'URL de base de chaque rôle de service. Pas de validation à deux, pas d'audit de qui a fait quoi, et pas de procédure reproductible pour les demandes RGPD (SEC-GDPR est retenue) |
| **D. Un outil d'administration tiers** (un constructeur d'interfaces d'administration low-code) | Écrans rapides | Il se connecte à la base, donc contourne les rôles par service et les vérifications que font les services. Il a ses propres comptes hors d'`identity`, c'est un produit à état de plus sur l'unique hôte, et il n'utilise ni nos composants ni nos jetons de design |
| **E. Une application web séparée sur sa propre adresse** (retenue) | Son cookie, sa CSP, son bundle ; réutilise `gateway` et la pile web | Un conteneur, un hôte et une cible de redirection de plus |

## Décision

1. **E.** Le back-office est une SPA séparée sur sa propre adresse. Il n'apparaît nulle part dans
   l'application AREA : aucun lien, aucune route, aucune chaîne dans le bundle de `web`. Il utilise la
   même pile et la même bibliothèque de composants que `web` (contrat, section 11).
2. **La connexion** utilise un compte AREA, puis une **seconde étape de vérification**. Un compte sans
   rôle est refusé (l'écran « accès refusé »).
3. **Six rôles fixes** : lecture seule, support, ops, confidentialité, produit, administrateur. La matrice
   des permissions du design (`v3/V3BOEquipeMatrice.dc.html`) fait référence. Les rôles sont stockés par
   `identity`, qui fait autorité sur eux ; `gateway` vérifie la permission de chaque route du back-office.
4. **Les actions graves demandent une seconde personne.** Une demande reste en attente jusqu'à ce qu'un
   autre membre qui a le droit d'approuver (le rôle administrateur dans la matrice) l'accepte ; personne
   n'approuve sa propre demande. Les actions les plus graves (supprimer un compte, par exemple) obligent
   aussi à retaper la cible. Le motif est facultatif, sauf pour l'accès au compte d'un utilisateur, où un
   motif et un ticket de support sont obligatoires ; cet accès est en lecture seule par défaut, limité à
   une durée de 15 minutes à 1 heure, et annoncé à l'utilisateur par e-mail.
5. **Comment il atteint le serveur.** Seul `gateway` le sert, sous un préfixe dédié, `/v1/admin/...`
   (public `/api/v1/admin/...`), décrit dans `server/api/openapi.yaml` avec ses réponses d'erreur comme
   toute autre route (contrat, section 7). Traefik route l'hôte du back-office vers le nouveau conteneur,
   et seulement `/api/v1/admin` sur cet hôte vers `gateway`. Les appels sont de même origine, donc le
   cookie de session est un cookie `__Host-` distinct, propre à l'hôte du back-office. `gateway` doit
   quand même refuser une session utilisateur ordinaire sur ces routes, car `/api` de l'hôte principal
   l'atteint aussi.
6. **Staging.** Chaque environnement a son propre hôte de back-office et ses propres comptes, puisque
   chacun a sa propre base `identity`. Le badge d'environnement du design ne peut pas être figé au build
   (mêmes octets dans les deux) : le back-office le lit auprès du serveur à l'exécution.

## Conséquences

**Positives**

- Une faille dans `web` ou une session utilisateur volée n'ouvre pas le back-office.
- Pas de nouveau service : `gateway`, `identity` et les contrats gRPC existants restent le seul chemin
  vers les données.

**Négatives et coûts acceptés**

- Un client de plus dans l'invariant 1 (contrat 1.3.0, déjà amendé), un service Compose de plus, un hôte
  de plus dans `compose.yaml`, `deploy/traefik/dynamic.yml` (les règles gagnent un critère `Host`) et
  `compose.prod.yaml`.
- Sa propre CSP, dans sa propre configuration nginx.
- Une cible de redirection de plus dans la liste qu'accepte `identity`. Cette liste n'existe pas encore :
  elle est créée avec OIDC et le back-office en est une entrée dès le départ.
- Les routes du back-office apparaissent dans la référence publique de l'API. Rien ne repose sur le fait
  de les cacher.

**Ouvert**

- **La seconde étape.** Aucune n'est construite : ni TOTP, ni code par e-mail, ni WebAuthn. Le design
  montre un code à 6 chiffres d'une application d'authentification et une clé de sécurité. Le choix
  revient à l'[ADR 0024](0024-authentication-built-by-the-team.md) (authentification).
- **La session du back-office** : sa durée, et si `identity` la marque « seconde étape passée ».
- **Le transport des rôles** : dans le jeton interne (pour que l'appelé puisse aussi les vérifier) ou par
  un appel de `gateway` à `identity` à chaque requête.
- **Où vivent les approbations en attente** (une table dans `identity`, ou ailleurs), et le **journal
  d'audit** des actions graves, qui relève de l'[ADR 0021](0021-assisted-account-access.md).
- **Rôles personnalisés** : le design dessine aussi « créer un rôle ». Cet ADR fixe six rôles ; ajouter
  des rôles personnalisés demande une nouvelle décision.
- L'adresse locale du back-office en développement (une règle `Host` comme `admin.localhost`, ou un
  second port) se choisit au moment de le construire.

## ADR liés

- [ADR 0008](0008-image-publication-and-deployment.md) : staging et production, mêmes images.
- [ADR 0011](0011-architecture-microservices-grpc.md) : `gateway`, seul point d'entrée public.
- [ADR 0012](0012-api-http-openapi-scalar.md) : le contrat OpenAPI que rejoignent les nouvelles routes.
- [ADR 0017](0017-service-identity-and-webhooks.md) : la confiance entre services, sur laquelle reposent
  les vérifications de rôle.
- ADR 0021 (journal d'audit des actions graves) et ADR 0024 (authentification), écrits en parallèle.
