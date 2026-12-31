> **Traduction** de [`adr/0027-identity-library.md`](../../en/adr/0027-identity-library.md). En cas d'écart, la version anglaise fait foi.

# ADR 0027 : Lib d'identité, second facteur et rôles de plateforme

- **Statut** : Proposé
- **Date** : 2026-12-26
- **Décideurs** : Chezrush ; le groupe doit encore confirmer
- **Jalon** : Final Product (implémenté : le module, #669 ; comptes, confirmation et mots de passe, #670 ; sessions, #671 ; rôles de plateforme, #672 ; fournisseurs de connexion sans leurs parcours, #674 ; événements, #675 ; TOTP et codes de secours avec leurs routes, #500 et #501 ; la première connexion de l'équipe, #673)
- **Remplace** : à l'acceptation, des parties du [0018](0018-back-office-separate-site.md) (décisions 3 et 4) et du [0021](0021-assisted-account-access.md) (seconde validation des modifications)
- **Remplacé par** : en partie, [0028](0028-mobile-passkeys.md) (les passkeys mobiles sont faites)

## Contexte

Le back office et les outils de développement ont besoin de ce qu'`identity` n'a pas : des rôles de
plateforme, un second facteur, des sessions qui retiennent comment elles ont été ouvertes et un journal
d'audit. La connexion par un fournisseur externe reste à construire.
L'[ADR 0024](0024-authentication-built-by-the-team.md) reste valable : l'équipe écrit l'authentification
et prend la cryptographie dans des bibliothèques. Cet ADR dit où vit ce code et tranche les points qui
changent le schéma et les contrats.

La liste des fonctionnalités a été comparée à la documentation officielle de Better Auth 1.7. Nous en
reprenons des idées, pas la bibliothèque (ADR 0024, option C).

## Où vit le code

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| A. Réorganiser `server/internal/identity` | Aucun nouveau module | Les autres services ne peuvent pas l'importer (contrat § 6) |
| B. Un paquet `server/pkg/authkit` dans le module serveur | Aucun changement de build | Pas séparé : il peut finir par importer le serveur, retenu par une seule règle de lint |
| C. **Un module Go séparé, `authkit/`** (retenu) | Le compilateur et `go.mod` garantissent l'indépendance ; chaque service peut l'importer | Contexte de build Docker, détection des changements en CI, `Makefile` et arborescence du contrat à changer |
| D. Un autre dépôt | Totalement indépendant, versionné | Un changement demande deux PR et une publication ; l'évaluation lit un seul dépôt |

**Décision : C.** `authkit/` est à la racine du dépôt et n'importe rien de `server/`.

Elle s'utilise à deux niveaux :

- `identity` importe toute la lib. C'est **le seul service qui accède aux données d'identité**
  (invariant 4).
- `gateway`, `workflow`, `engine` et `connector` n'importent que `authkit/principal` et
  `authkit/access` : qui appelle, avec quels rôles et permissions. Ces paquets n'ont besoin d'aucune base.

Le serveur fournit à la lib, par de petites interfaces : le stockage, le hachage des mots de passe,
l'aléa et le chiffrement (implémentés par `platform/crypto`, le contrat § 6 garde donc un seul endroit
pour la cryptographie), une horloge, un client HTTP sortant (`platform/egress`) et un envoi d'e-mails.
La lib renvoie des valeurs Go ; `gateway` reste la seule surface HTTP et `openapi.yaml` reste le contrat.
Il n'y a pas de système de plugins.

```
authkit/
  principal/  access/                       appelant, rôles de plateforme, permissions (tout service)
  password/  verification/  session/        comptes, jetons à usage unique, sessions
  secondfactor/{totp,recovery,passkey}/     second facteur
  federation/ providers/{google,microsoft}/ connexion par un fournisseur externe
  team/  admin/  apikey/  lifecycle/        étapes suivantes
  protect/  audit/  events/                 verrouillage, journal d'audit, outbox
  storage/ postgres/                        interfaces et leur implémentation sqlc
```

## Fournisseurs externes

Comme les `socialProviders` de Better Auth, la lib est initialisée avec les fournisseurs à utiliser et
leurs secrets ; elle construit ensuite la demande d'autorisation, échange le code et vérifie l'ID token.

```go
authkit.New(authkit.Config{
    Providers: []authkit.Provider{google.New(id, secret), microsoft.New(id, secret, tenant)},
})
```

Le serveur lit les secrets dans l'environnement. Ils n'atteignent jamais un client ni un journal.

| Point | Options | Choix et raison |
|---|---|---|
| Être nous-mêmes fournisseur (« Se connecter avec AREA ») | Construire un fournisseur OAuth 2.1 / OIDC ; ne pas le faire | **Ne pas le faire** : aucune application tierce n'en a besoin, et c'est la plus grosse surface d'attaque de la liste |
| Accès délégué aux Services | Le déplacer dans la lib ; le garder dans `connector` | **Le garder dans `connector`** : OIDC dit qui est l'utilisateur, OAuth 2.0 ce que le produit peut faire ; seul `connector` lit les jetons tiers |
| Qui échange le code | `gateway` ; `identity` | **`identity`**, derrière `gateway` |
| Lier le parcours au navigateur | `state` seul ; `state`, `nonce`, PKCE et un court cookie `__Host-` | **Le second** : une URL de retour volée ne sert à rien dans un autre navigateur |
| Compte avec la même adresse e-mail | Lier automatiquement si vérifiée ; refuser et lier depuis les paramètres | **Jamais automatique.** L'utilisateur ajoute un fournisseur depuis ses paramètres, connecté |
| Compte sans mot de passe | Interdire ; autoriser | **Autoriser** ; la dernière méthode de connexion ne peut pas être retirée |
| Clé d'une identité externe | Adresse e-mail ; émetteur et `sub` | **Émetteur et `sub`** ; pour Microsoft, le locataire (`tid`) est vérifié |
| Mobile | Jeton dans la redirection ; code à usage unique avec PKCE | **Code à usage unique**, renvoyé à un lien d'application exact, échangé avec le vérifieur de l'application |

Google et Microsoft viennent en premier. Une identité qui sert à se connecter (schéma `identity`) et une
connexion à un Service (schéma `connector`) restent séparées, même pour le même compte Google.

## Rôles de plateforme

Les rôles de plateforme et les rôles d'équipe ([ADR 0020](0020-ownership-and-teams.md)) ont tous deux un
`owner` et un `admin`. Ce sont **deux types distincts, dans deux tables distinctes**, pour que le
propriétaire d'une équipe ne puisse jamais être pris pour le propriétaire de la plateforme.

| Option | Pour | Contre |
|---|---|---|
| Un seul rôle par membre du personnel, six rôles (ADR 0018) | Simple | N'exprime ni un propriétaire, ni un développeur, ni une personne à deux métiers |
| Rôles personnalisés modifiables à l'exécution | Souple | Un éditeur de permissions à construire et à sécuriser |
| **Rôles fixes cumulables** (retenu) | Couvre les cas d'une petite équipe ; la matrice se teste case par case | Plus de combinaisons à tester |

Rôles : `owner`, `admin`, `support`, `ops`, `privacy`, `product`, `read_only`, `dev`.

- `owner` est la personne qui détient le compte. Il y en a exactement un, posé et transféré seulement en
  ligne de commande sur le serveur. L'owner peut tout faire et n'a besoin de l'accord de personne.
- `admin` a tous les rôles métier (`support`, `ops`, `privacy`, `product`, `read_only`), pas `dev`. Un
  admin ne donne et ne retire que les rôles métier, jamais `owner`, `admin` ni `dev`, et ne peut ni
  désactiver ni réinitialiser un autre admin ou l'owner.
- `dev` ouvre les outils de développement. Ils utilisent **une base dédiée qui ne contient que des données
  de développement** ; aucune donnée de production n'est accessible par ce rôle.
- Les actions graves (ADR 0018) demandent toujours une seconde personne, un autre `admin` ou l'`owner`,
  sauf quand c'est l'`owner` qui agit.

**Accès assisté** (ADR 0021) : `support`, `admin` et `owner` n'ont plus besoin qu'un second
administrateur valide chaque modification. Le motif est obligatoire, un rapport de la session est rédigé
et l'utilisateur est prévenu. Les autres limites de l'ADR 0021 restent : session séparée, durée limitée,
lecture seule par défaut, aucun secret visible, aucun parcours OAuth, journal d'audit.

## Second facteur

| Méthode | Choix |
|---|---|
| TOTP (application d'authentification) | **Construit.** Obligatoire pour tout rôle du personnel dès la première connexion ; facultatif pour les utilisateurs |
| Passkey (WebAuthn) en second facteur | **Construit**, en plus du TOTP. Sans passkey sous la main, on utilise le TOTP |
| Passkey sans mot de passe | Plus tard, pour les utilisateurs seulement |
| Code envoyé par e-mail | **Pas un second facteur** : la boîte mail réinitialise déjà le mot de passe. Il ne sert qu'à garder le premier enregistrement |

**Premier enregistrement d'un membre du personnel** : mot de passe, puis code à 6 chiffres envoyé par
e-mail, puis enregistrement du TOTP. Rien d'autre n'est accessible avant la confirmation du TOTP.
Enregistrer avec le seul mot de passe laisserait celui qui l'a volé y associer son téléphone.

| Point | Options | Choix et raison |
|---|---|---|
| Entre le mot de passe et la seconde étape | Une session à moitié authentifiée ; un défi séparé | **Défi** : usage unique, 5 minutes, 5 essais ; aucune session n'existe avant la seconde étape |
| Ce que retient la session | Rien ; niveau et heure de la seconde étape | **`aal`, heure et méthode**, pour que `gateway` puisse les exiger |
| Actions sensibles | Se fier à la session ; redemander | **Redemander** après 10 minutes |
| « Se souvenir de cet appareil » | Oui ; non | **Non** pour le personnel ; à décider plus tard pour les utilisateurs |
| TOTP | Écrire la RFC 6238 ; `pquerna/otp` | **Bibliothèque**, l'ADR 0024 demande des briques éprouvées. Un pas de temps déjà utilisé est refusé |
| WebAuthn | L'écrire ; `go-webauthn/webauthn` | **Bibliothèque**. Les deux bibliothèques demandent la justification du contrat (§ 6) |
| Domaine des passkeys (RP ID) | Domaine parent partagé ; un par hôte | **Un par hôte** (application, back office, staging, localhost) : une faille dans l'un n'ouvre pas l'autre. Les origines Android se règlent quand les passkeys mobiles sont construites |
| Secrets TOTP au repos | En clair ; chiffrés | **Chiffrés** avec une clé d'`identity` (`IDENTITY_TOTP_KEY`, 32 octets fournis par l'environnement), dont l'identifiant est stocké avec chaque secret |

**Perte de tous les facteurs.** Dix codes de secours à usage unique de
16 caractères (80 bits aléatoires), stockés hachés en SHA-256, affichés une fois ; pour le
personnel, ils ne font qu'ouvrir un nouvel enregistrement TOTP. Sans eux : un `admin` réinitialise un
utilisateur ou un membre du personnel, seul l'`owner` réinitialise un `admin`, et l'`owner` se
réinitialise en ligne de commande sur le serveur. Chaque réinitialisation est auditée et notifiée par
e-mail. Un membre du personnel ne peut pas retirer son dernier facteur.

## Sessions

Jetons opaques stockés hachés, comme aujourd'hui (ADR 0024) ; aucun cache de session dans un cookie, une
session révoquée s'arrête donc à la requête suivante. Utilisateurs : 30 jours glissants, 90 jours au
maximum (avant #671 : 7 jours fixes). Back office et outils de développement : 8 heures au maximum,
30 minutes d'inactivité.

## Conséquences

**Positives**

- Un seul endroit pour les comptes, les sessions et les rôles, lisible et testable sans les services.
- Les services vérifient les permissions avec les mêmes types et la même matrice.

**Négatives et coûts acceptés**

- Un second module Go : build, CI et configuration du lint changent.
- Le [contrat de code](../CODE_CONTRACT.md) doit être amendé dans sa propre PR, avec deux approbations :
  sections 1 et 2 (le module), 6 (bibliothèques, frontières), 17 (rôles et acteur dans le jeton interne)
  et 18 (les fournisseurs de connexion vivent dans `authkit/providers`).
- Sans seconde validation, un seul membre `support` peut modifier l'AREA d'un utilisateur. Le contrôle
  vient après : rapport, journal d'audit et e-mail à l'utilisateur.
- Le TOTP obligatoire fait d'un téléphone perdu un cas de support.
- Celui qui détient à la fois le mot de passe et la boîte mail d'un nouveau membre du personnel peut
  s'enregistrer à sa place.
- La lib recoupe les fonctionnalités SEC-AUTH et SEC-GDPR et leurs tickets. Le groupe doit convenir de
  qui construit et défend quoi.

**Ouvert**

- Le découpage du travail en PR et entre les membres.
- Ce que sont les outils de développement, où ils tournent et où vivent leurs comptes.
- La rotation de la clé de chiffrement TOTP.

**Non prévu** : être fournisseur OAuth, SAML et SCIM, liens magiques, noms d'utilisateur, numéros de
téléphone, comptes anonymes, liaison automatique des comptes. Les jetons personnels, les équipes, l'accès
assisté, l'export et la suppression viennent après la première étape.

## ADR liés

- [ADR 0011](0011-architecture-microservices-grpc.md) : les services et `gateway` comme seul point d'entrée.
- [ADR 0018](0018-back-office-separate-site.md), [ADR 0020](0020-ownership-and-teams.md),
  [ADR 0021](0021-assisted-account-access.md), [ADR 0024](0024-authentication-built-by-the-team.md).
