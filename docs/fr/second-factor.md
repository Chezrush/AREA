# Second facteur : application d'authentification, passkeys et codes de secours

Le second facteur d'un compte ([ADR 0027](adr/0027-identity-library.md)) : la bibliothèque
(`authkit/secondfactor`), les appels d'`identity` et les routes publiques.

**Ce qui existe aujourd'hui** : un utilisateur connecté peut enrôler une application d'authentification,
obtenir des codes de secours, les remplacer, retirer l'application et enregistrer des passkeys par l'API. Dès
qu'un facteur est activé, la connexion demande une seconde étape : un code de l'application, une passkey ou
un code de secours. Une passkey sert aussi à se réauthentifier. Le client web et l'application mobile proposent
les trois méthodes, l'application seulement là où une passkey peut marcher ([passkeys](mobile/passkeys.md)). Les
passkeys se gèrent sur `/settings/security` sur le web et dans **Réglages > Sécurité** dans l'application ; aucun
écran ne gère encore l'application d'authentification (#508, #512). Un compte d'équipe sans TOTP doit l'enrôler à
la connexion (ci-dessous), par l'API seulement. La connexion par passkey sans mot de passe (#507) viendra plus tard
(ADR 0027). Le back-office n'a pas
encore de route de connexion (#423), donc pas de route de passkey non plus.

## Se connecter

1. `POST /api/v1/auth/login` avec le bon mot de passe répond `202` avec `challenge`, `methods`
   (`totp`, `passkey`, `recovery_code`) et `expiresAt`. Aucune session, aucun cookie ni jeton n'existe
   encore. Un compte sans facteur confirmé reçoit toujours `200`.
2. Avec une passkey, `POST /api/v1/auth/login/passkey-options` avec `challenge` répond `publicKey`, les
   options de `navigator.credentials.get`, limitées aux passkeys du compte.
3. `POST /api/v1/auth/login/second-step` avec `challenge`, `method`, `session` (`cookie` ou `bearer`) et la
   preuve répond `200` avec la session, comme la connexion. La preuve est `code` pour `totp` et
   `recovery_code`, et `credential` (la réponse du navigateur) pour `passkey`.

| Réponse de la seconde étape ou de ses options | Sens |
| --- | --- |
| `401 auth.invalid_second_step` | Code faux ou déjà utilisé, réponse de passkey non acceptée, ou méthode que le compte n'a pas |
| `401 auth.challenge_expired` | Le défi est inconnu, a plus de 5 minutes, a déjà servi ou a eu 5 essais : redonner le mot de passe |
| `429 auth.rate_limited` | Options seulement : trop de demandes pour ce défi ou depuis cette adresse |

- Demander les options n'est pas un essai sur le défi. Les demandes refusées sont bornées par les valeurs des
  limites de connexion (`GATEWAY_LOGIN_*`), dans des compteurs à part ; une demande servie n'est pas comptée.
- Seul le condensat SHA-256 d'un défi est stocké (`login_challenges`). Un essai est compté avant la
  vérification du code, et la session n'est écrite que si le défi existe encore : des requêtes envoyées en
  même temps ne peuvent ni dépasser la limite ni ouvrir deux sessions.
- La session a le niveau d'assurance 2 et enregistre quand et comment l'étape a été passée.
  `GET /api/v1/auth/me` répond `secondStep.enabled` et, pour une telle session, `secondStep.passedAt`. Une
  session ouverte avant l'activation du TOTP reste au niveau 1.
- **Un défi accepte 5 essais, et la gateway borne le nombre de défis et d'échecs** (tableau ci-dessous). Les
  défis expirés d'un compte sont supprimés au suivant.
- Chaque essai est journalisé (`authentication attempt`, `operation: second_step`), jamais le code. Un bon mot
  de passe qui ouvre un défi a pour résultat `second_step_required`, et `identity` journalise
  `second_step.challenged` et `second_step.refused` avec l'identifiant de l'utilisateur, jamais le code ni le
  défi.

## Première connexion d'un membre de l'équipe

Un compte avec un rôle de plateforme et sans TOTP confirmé n'obtient **aucune session**, quel que soit son
autre facteur (passkey, codes de secours) ([ADR 0027](adr/0027-identity-library.md)) :

| Étape | Appel | Réponse |
| --- | --- | --- |
| Mot de passe | `POST /api/v1/auth/login` | `202` avec `challenge`, `enrolmentRequired: true`, `methods: []` ; un code à 6 chiffres part à l'adresse e-mail, dans la langue du compte |
| Code e-mail | `POST /api/v1/auth/login/enrolment/totp` avec `challenge` et `code` | `200` avec le `secret` TOTP et l'`uri`, cette seule fois |
| TOTP | `POST /api/v1/auth/login/enrolment/totp/confirm` avec `challenge`, `code` et `session` | `200` avec la session (niveau d'assurance 2) et dix `recoveryCodes`, cette seule fois |

- Le code e-mail sert une fois, dure 10 minutes et admet 5 essais. Accepté, il donne 10 minutes de plus à
  l'enrôlement. Un seul défi par compte : se reconnecter le remplace et envoie un nouveau code, **sans rendre
  d'essais**.
- **Limites du compte**, répondues `429 auth.rate_limited` avec `Retry-After` : un e-mail par minute et 5 par
  heure ; 5 codes essayés en 10 minutes ; et aucun nouveau code tant qu'un défi dont le code a été accepté est
  encore vivant, pour que qui ne connaît que le mot de passe ne puisse pas interrompre un enrôlement. Un envoi
  échoué compte.
- **Ce que ces limites laissent possible** : ce sont celles du compte, donc qui a le mot de passe peut épuiser
  les e-mails et les essais, à nouveau après chaque fenêtre, et retarder la vraie première connexion. Des codes
  reçus par e-mail sans les avoir demandés en sont le signe.
- Seuls des condensats sont stockés (`enrolment_challenges`) ; celui du code demande aussi le jeton du défi,
  qui n'est pas stocké : une copie de la base ne donne pas le code. Le code n'est écrit ni dans l'outbox ni
  dans la file de travaux : l'e-mail part pendant l'appel, et `503 server.unavailable` veut dire qu'il n'est
  pas parti.
- `401 auth.invalid_second_step` est un code faux ; `401 auth.challenge_expired` un défi inconnu, expiré,
  utilisé, remplacé ou épuisé ; `409 auth.enrolment_not_started` une confirmation avant le code e-mail.
- **Avec le seul mot de passe, aucun TOTP ne peut être enrôlé** : l'enrôlement demande le code e-mail, et
  `POST /api/v1/auth/factors/totp` demande une session.
- **Toute session d'un compte d'équipe est vérifiée** : elle ne compte que si elle a passé une seconde étape
  et que le compte a un TOTP confirmé. Donner un rôle, rouvrir un enrôlement avec un code de
  secours et confirmer l'enrôlement **suppriment** aussi les sessions du compte : un ancien jeton reste mort
  ensuite. Aucune route `/v1/admin` n'existe encore
  (#423) : toute route qui demande une session, actuelle ou future, est fermée à un tel compte.
- **Un facteur enregistré avant le premier rôle n'est pas digne de confiance** : il a pu l'être avec le seul
  mot de passe. Le rôle retire l'application d'authentification, les codes de secours et les passkeys
  ([rôles de la plateforme](platform-roles.md)), et l'enrôlement ci-dessus se déroule à la connexion suivante.
  Un enregistrement de passkey encore en cours quand le rôle est donné ne stocke rien.
- La passkey est un ajout, proposé après le TOTP, jamais à sa place. Une fois connecté, un membre de l'équipe
  l'enregistre comme tout le monde (`/settings/security` sur le web, **Réglages > Sécurité** dans
  l'application). Sans la passkey sous la main, le TOTP connecte.
- **Aucun client ne configure encore l'enrôlement** (écrans du back-office : #313) : le web et le mobile
  disent que le compte n'a pas d'application d'authentification. Un membre de l'équipe s'enrôle avec les
  trois appels ci-dessus.
- Un code de secours de l'équipe ne fait que rouvrir un enrôlement (`totp.Reopen`) ; le mot de passe seul
  ramène alors au code e-mail. **Aucune route n'appelle encore `Reopen`** : un membre de l'équipe qui a perdu
  son téléphone n'a pas de retour possible par l'API.

Pour essayer : donner un rôle à un compte confirmé
(`docker compose exec identity /service staff grant vous@example.org support`), puis :

```sh
curl -i http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"vous@example.org","password":"<mot de passe>","session":"bearer"}'
# le code est dans Mailpit
curl -i http://localhost:8080/api/v1/auth/login/enrolment/totp -H 'Content-Type: application/json' \
  -d '{"challenge":"<challenge>","code":"<code e-mail>"}'
curl -i http://localhost:8080/api/v1/auth/login/enrolment/totp/confirm -H 'Content-Type: application/json' \
  -d '{"challenge":"<challenge>","code":"<code de l’application>","session":"bearer"}'
```

## Connexion au back-office

La bibliothèque et `identity` savent ouvrir une session de back-office, aux durées plus courtes (30 minutes
sans usage, 8 heures au plus). **Aucune route publique ni aucun cookie n'en demande encore** : les routes du
back-office sont #423 et #424.

- L'hôte la demande à l'**étape du mot de passe** : `LoginRequest.back_office` d'`identity`, posé par la
  gateway d'après la route appelée. Le défi de connexion ou d'enrôlement l'enregistre (colonne `back_office`),
  et la session qui termine la connexion la reprend de là. La seconde requête ne peut pas le changer.
- Seul un **compte d'équipe qui passe la seconde étape** en obtient une. Tout autre compte reçoit
  `auth.invalid_credentials`, comme pour un mot de passe faux, même avec le bon mot de passe et même s'il n'est
  pas confirmé ou a un second facteur : aucun défi n'est créé. Un membre de l'équipe sans TOTP s'enrôle
  d'abord, comme ci-dessus, et l'enrôlement finit sur une session de back-office.
- La règle tient aussi sous la connexion : `session.Open` et les requêtes de session refusent une session de back-office à une
  étape ou d'un compte sans rôle, et une telle session ne compte plus quand le dernier rôle est retiré. Un rôle
  retiré entre le mot de passe et la seconde étape répond `auth.challenge_expired`, et un enrôlement
  refusé ainsi n'active aucun TOTP.
- `CompleteSecondStep` et `ConfirmStaffEnrolment` répondent `back_office`, pour que la gateway ne pose jamais
  un jeton de back-office comme cookie du produit, ni l'inverse. `ValidateSession` répond `back_office`,
  `assurance_level` et `platform_roles` (les rôles détenus à cet instant), dont la garde de #423 a besoin.

## La seconde étape, et ce qui la décide

Un compte reçoit un défi dès qu'il a un facteur, TOTP ou passkey sur n'importe quel hôte : jamais de session
avec le mot de passe seul. `methods` propose `passkey` pour les passkeys de cet hôte ; un membre de l'équipe
doit aussi avoir le TOTP. Un compte dont toutes les passkeys sont d'un autre hôte passe avec un code de
secours ; s'il n'en reste aucun, `methods` est vide.

Une méthode est une valeur de `secondfactor.Method` donnée à `secondfactor.New` : le défi et la route gardent
leur forme ; une méthode peut demander un nouveau champ facultatif dans la requête.

## Se réauthentifier avec une passkey

`POST /api/v1/auth/reauthenticate/passkey-options` répond les options, liées à la session, puis
`POST /api/v1/auth/reauthenticate` avec `{"method":"passkey","credential":…}` prouve qui est l'utilisateur.
L'authentificateur doit vérifier l'utilisateur
(code PIN ou biométrie). Sans `method`, la route prend `password` comme avant. Une réponse refusée vaut `401 auth.invalid_second_step`
et compte comme une connexion échouée, comme un mauvais mot de passe. Les options répondent
`409 auth.factor_not_enabled` sans passkey sur cet hôte, et `403 auth.factor_required` à un membre de
l'équipe sans TOTP.

## Limites d'essais

La gateway compte dans Redis, avec le mécanisme du limiteur de connexion. Au-delà d'une limite, la réponse est
`429 auth.rate_limited` avec `Retry-After`, la même pour tous les comptes.

| Ce qui est compté | Clé | Défaut | Réglage (`GATEWAY_…`) |
| --- | --- | --- | --- |
| Secondes étapes échouées (code faux, défi épuisé) | adresse IP | 20 en 15 min | `SECOND_STEP_IP_LIMIT`, `SECOND_STEP_WINDOW` |
| Étapes échouées d'un enrôlement staff | adresse IP, compteur propre | 20 en 15 min | `SECOND_STEP_IP_LIMIT`, `SECOND_STEP_WINDOW` |
| Défis de connexion non passés | adresse e-mail et adresse IP | 5 en 15 min | `SECOND_STEP_ACCOUNT_LIMIT`, `SECOND_STEP_WINDOW` |
| Défis de connexion non passés | adresse e-mail, toutes adresses IP | 10 en 1 h | `SECOND_STEP_EMAIL_LIMIT`, `SECOND_STEP_EMAIL_WINDOW` |
| Codes faux à la confirmation du TOTP | utilisateur | 5 en 15 min | `TOTP_CONFIRM_ACCOUNT_LIMIT`, `TOTP_CONFIRM_WINDOW` |
| Codes faux à la confirmation du TOTP | adresse IP | 20 en 15 min | `TOTP_CONFIRM_IP_LIMIT`, `TOTP_CONFIRM_WINDOW` |
| Mots de passe faux à la réauthentification | ceux des connexions échouées | | `LOGIN_…` |

- **Pourquoi compter les défis** : la seconde étape porte un défi et aucun compte, et la gateway ne demande pas
  à `identity` à qui il est avant de l'essayer. Elle connaît l'adresse e-mail au moment où elle remet le défi,
  après un bon mot de passe, et compte donc là : au-delà de la limite, la connexion répond `429` et ne remet
  pas le défi. `identity` l'a alors déjà créé et a journalisé `second_step.challenged` : la connexion refusée
  compte donc aussi comme une connexion échouée, et après 5 depuis une adresse (50 par e-mail en une heure) la
  connexion est refusée avant d'interroger `identity`. Un code n'est pas encore une preuve de
  réauthentification ; ses refus compteront comme un mot de passe faux. Une seconde étape réussie rend son défi. L'API interne ajoute seulement
  l'utilisateur à la réponse d'une connexion avec défi, pour les journaux, et personne n'apprend rien sur un compte sans son mot de passe.
- **Enrôlement staff** : ses défis ne sont pas comptés ici. `identity` borne les e-mails et les codes du
  compte (voir la première connexion plus haut).
- **Ce qui reste** : avec le mot de passe et beaucoup d'adresses IP, 10 défis par heure font 50 codes par heure
  (jusqu'au double à cheval sur la fin d'une fenêtre). Environ 3 codes sur un million sont acceptés à un
  instant donné : un attaquant patient a environ 0,4 % de réussite par jour. Surveiller les indicateurs de la
  [fiche de preuve](security/sec-auth.md).
- **Jamais de blocage définitif** : une fenêtre commence à son premier décompte et un refus ne la prolonge pas.
  Mais qui a le mot de passe peut remplir de nouveau la limite après chaque fenêtre et, pendant ce temps,
  tenir le propriétaire à l'écart de la seconde étape. Les sessions déjà ouvertes continuent de marcher. Réinitialiser le
  [mot de passe](password-reset.md) l'arrête.
- **Sans Redis, les essais passent** et `rate limit not enforced` est journalisé, comme à la connexion. Un défi
  n'accepte toujours que 5 essais, comptés par la base.

## Routes

Toutes demandent une session. « Récente » veut dire que l'utilisateur a prouvé qui il est sur cette session
il y a moins de 10 minutes, à la connexion ou avec `POST /api/v1/auth/reauthenticate`
(`403 auth.reauthentication_required` sinon).

| Route | Effet | Récente | Erreurs propres |
| --- | --- | --- | --- |
| `GET /api/v1/auth/factors` | TOTP activé et depuis quand, codes de secours restants, passkeys (nom, création, dernier usage, synchronisation). Aucun secret, aucune clé | non | |
| `POST /api/v1/auth/factors/totp` | Un nouveau secret et son URI `otpauth://`, cette seule fois | oui | `409 auth.factor_already_enabled` |
| `POST /api/v1/auth/factors/totp/confirm` | `{"code":"123456"}` active le TOTP et rend dix codes de secours, cette seule fois | oui | `429 auth.rate_limited`, `401 auth.invalid_second_step`, `409 auth.enrolment_not_started`, `409 auth.factor_already_enabled` |
| `DELETE /api/v1/auth/factors/totp` | Supprime le secret, et les codes quand aucune passkey ne reste | oui | `409 auth.factor_not_enabled`, `403 auth.factor_required` (équipe) |
| `POST /api/v1/auth/factors/recovery-codes` | Dix nouveaux codes ; les anciens cessent de marcher | oui | `409 auth.factor_not_enabled` |
| `POST /api/v1/auth/factors/passkeys/options` | `publicKey` pour `navigator.credentials.create`, valable 5 minutes | oui | `403 auth.factor_required` (équipe sans TOTP) |
| `POST /api/v1/auth/factors/passkeys` | `{"name", "credential"}` enregistre la passkey (`201`), avec dix codes de secours quand c'est le premier second facteur | oui | `422 auth.passkey_rejected`, `409 auth.enrolment_not_started` (cérémonie utilisée, expirée ou d'une autre session), `409 auth.passkey_already_registered`, `403 auth.factor_required` |
| `PATCH /api/v1/auth/factors/passkeys/{passkeyId}` | `{"name"}` la renomme | non | `404 auth.passkey_not_found` |
| `DELETE /api/v1/auth/factors/passkeys/{passkeyId}` | La retire, et les codes quand aucun facteur ne reste | oui | `404 auth.passkey_not_found`, `403 auth.factor_required` (équipe sans TOTP) |

- Aucune ne prend d'`Idempotency-Key` : un rejeu ne doit rendre ni secret ni codes stockés. Si la réponse de
  la confirmation est perdue, demander de nouveaux codes.
- Activer et retirer le TOTP envoient un e-mail dans la langue du compte, par
  l'[outbox](architecture/README.md) : l'événement est écrit dans la transaction du changement. Celui d'un
  retrait dit si une passkey reste, et avec elle la seconde étape et les codes de secours.
- Ajouter et retirer une passkey envoient un e-mail de la même façon ; celui d'un retrait dit si un autre
  facteur reste.
- Les lignes de journal `totp.enabled`, `totp.disabled` et `recovery_codes.regenerated` nomment
  l'utilisateur, jamais un secret ni un code.
- Les codes faux à la confirmation sont limités (ci-dessus). Un enrôlement en attente n'expire pas.

## Essayer

La pile lancée (`make dev`), avec `$TOKEN` issu d'une connexion `"session":"bearer"` de moins de dix
minutes :

```sh
curl -i -X POST http://localhost:8080/api/v1/auth/factors/totp -H "Authorization: Bearer $TOKEN"
# ajouter `secret` à une application d'authentification, puis donner son code
curl -i http://localhost:8080/api/v1/auth/factors/totp/confirm -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"code":"123456"}'
curl -i http://localhost:8080/api/v1/auth/factors -H "Authorization: Bearer $TOKEN"
```

L'e-mail arrive dans Mailpit, le serveur de courrier de développement de la pile.

### Dans le client web

Ouvrir `http://localhost:8080` (pas `127.0.0.1`), se connecter, puis **Compte > Sécurité** (`/settings/security`).

1. Nommer une passkey et choisir **Ajouter une passkey**. Au premier second facteur, les dix codes de secours
   sont affichés, cette seule fois, jusqu'à ce que **Je les ai enregistrés** soit pressé.
2. Se déconnecter puis se connecter : après le mot de passe, la seconde étape propose **Utiliser ma passkey**.
3. De retour sur la page, la liste donne la date de création et de dernière utilisation de chaque passkey ;
   on les y renomme ou les supprime.

- Un changement qui demande une preuve d'identité récente ouvre un dialogue qui prend le mot de passe, ou une
  passkey du compte, puis fait le changement. Il suffit d'attendre dix minutes après la connexion pour le voir.
- Un navigateur sans `PublicKeyCredential.parseCreationOptionsFromJSON` ni `parseRequestOptionsFromJSON`
  (WebAuthn niveau 3) ne se voit proposer ni d'ajouter ni d'utiliser une passkey : la page et la seconde étape
  le disent, et les codes fonctionnent. La liste, le renommage et la suppression restent.
- Une demande annulée, ou un authentificateur qui détient déjà une passkey du compte, donne un message sur la page.

`pnpm --filter web e2e` lance `web/e2e/passkeys.spec.ts` dans Chromium avec un authentificateur virtuel : il
ajoute une passkey puis répond avec elle à la seconde étape. L'API y est simulée, les signatures n'y sont donc
pas vérifiées ; les tests d'`authkit` les vérifient.

## Ce que fait la bibliothèque

| Appel | Effet |
| --- | --- |
| `totp.Start` | Un nouveau secret, en attente, à la place de celui en attente. Rend l'URI `otpauth://` et le secret en base32, cette seule fois |
| `totp.Confirm` | Un code de l'application active le TOTP et rend dix codes de secours, cette seule fois |
| `totp.Status` | Activé, et depuis quand |
| `totp.Verify` | Vérifie le code d'une connexion |
| `totp.Disable` | Supprime le secret, et les codes de secours quand aucune passkey ne reste. Refusé à un membre de l'équipe |
| `totp.Reopen` | Pour l'équipe seulement : consomme un code de secours et recommence l'enrôlement ; l'ancien secret cesse de marcher aussitôt |
| `recovery.Use` | Un code de secours comme seconde étape. Refusé à un membre de l'équipe, qui n'a que `totp.Reopen` |
| `recovery.Regenerate` | Un nouveau jeu de dix codes pour un compte qui a le TOTP ou une passkey ; l'ancien cesse de marcher |
| `recovery.Remaining` | Le nombre de codes restants |

## Règles

- **Codes de l'application** : RFC 6238 avec SHA-1, 6 chiffres et des pas de 30 s, calculés par
  [`pquerna/otp`](https://github.com/pquerna/otp). Un pas avant et après le pas courant est accepté, pour un
  téléphone dont l'horloge diffère.
- **Un pas de temps sert une fois** : une fois un code accepté, le même et tout code plus ancien sont
  refusés. C'est la base qui compare les pas : deux requêtes avec le même code ne peuvent pas passer toutes
  les deux.
- **Codes de secours** : 80 bits aléatoires, affichés `XXXX-XXXX-XXXX-XXXX` en base32. La casse, les espaces
  et les tirets ne comptent pas à la saisie. Seul le condensat SHA-256 est stocké. Chacun sert une fois.
- **Un code de secours n'est consommé que si la session s'ouvre** : `recovery.Use` donne à la fonction qui
  ouvre la session sa propre transaction (`session.Sessions.In`) : la session et le code consommé sont
  validés ensemble, ou pas du tout.
- **Équipe** : le TOTP est obligatoire, il ne peut donc pas être retiré. Un code de secours ne fait que
  rouvrir son enrôlement.

## Passkeys

Un service est construit pour un hôte : `passkey.New(passkey.RelyingParty{ID, Name, Origins}, …)`.

| Appel | Effet |
| --- | --- |
| `BeginRegistration` | Les options de `navigator.credentials.create` ; les passkeys du compte sont exclues |
| `FinishRegistration` | Vérifie la réponse et enregistre la passkey sous un nom. Rend dix codes de secours quand c'est le premier second facteur du compte |
| `HasSecondFactor` | TOTP activé ou une passkey sur n'importe quel hôte : **la règle qui décide si la connexion demande une seconde étape** |
| `List` | Nom, création, dernier usage et synchronisation ; jamais la clé |
| `Rename`, `Delete` | Seulement une passkey du compte, sur cet hôte |
| `BeginSecondStep`, `VerifySecondStep` | L'assertion qui répond à un défi de connexion |
| `BeginReauthentication`, `Reauthentication` | L'assertion qui prouve de nouveau l'utilisateur d'une session (`session.Proof`) |

- **Une cérémonie est liée** au compte, à son type et au jeton de session ou au défi de connexion avec lequel
  elle a commencé, dont seul le condensat est stocké. Elle dure 5 minutes et sert une fois, **même quand la
  réponse est refusée**. Recommencer la remplace.
- **Un hôte, ses passkeys** : l'identifiant de la partie de confiance est stocké avec chaque passkey ;
  l'application, le back-office et la préproduction n'acceptent jamais celles des autres.
- **La vérification de l'utilisateur** (code PIN ou biométrie) est préférée pour les utilisateurs à la seconde
  étape, **obligatoire pour toute réauthentification** et **obligatoire pour l'équipe**.
- **Compteur de signatures** : une assertion dont le compteur n'a pas augmenté est refusée et journalisée
  (`passkey.possible_clone`), sauf si l'authentificateur n'a pas de compteur (0 avant et après). Les passkeys
  synchronisées n'en ont en général pas : leur copie n'est pas détectée ainsi.
- **L'équipe** active d'abord le TOTP : la passkey est un ajout. Retirer des passkeys ne retire jamais le
  TOTP. Un membre de l'équipe dont
  l'enrôlement est rouvert ne peut ni utiliser ni retirer une passkey avant de l'avoir confirmé.
- **Un utilisateur peut n'avoir qu'une passkey.** Ses codes de secours sont donnés avec le premier facteur et
  supprimés avec le dernier : une clé perdue n'est pas un compte perdu ; activer le TOTP ensuite donne un
  nouveau jeu à la place du premier. Savoir si un compte a un second facteur, c'est `HasSecondFactor`, jamais
  `List` ou `totp.Status` seuls.
- **L'attestation** n'est pas demandée (`none`) et aucun service de métadonnées n'est utilisé : `identity`
  n'appelle rien.

### Configuration

| Variable | Développement | Sur un hôte (`compose.prod.yaml`) |
| --- | --- | --- |
| `IDENTITY_WEBAUTHN_RP_ID` | `localhost` | `AREA_HOST` |
| `IDENTITY_WEBAUTHN_ORIGINS` (séparées par des virgules) | `http://localhost:${HTTP_PORT}` | `https://AREA_HOST` |
| `IDENTITY_WEBAUTHN_RP_NAME` | `AREA` | `AREA` |

`identity` ne démarre pas si l'identifiant n'est pas un domaine (une adresse IP est refusée) ou si une origine
n'est pas en `https` (`http` pour `localhost` seulement) sur ce domaine. Un navigateur n'utilise une passkey
que sur son domaine : ouvrir la pile de développement sur `localhost`, pas `127.0.0.1`. **Changer
l'identifiant rend les passkeys enregistrées inutilisables.** Sur un hôte, changer `AREA_HOST` en fait
partie. Les anciennes passkeys restent en base mais ne s'affichent plus et ne peuvent être ni utilisées ni
retirées par l'application. Leurs comptes comptent toujours comme ayant un second facteur : un utilisateur
sans TOTP se connecte avec un code de secours et enregistre une nouvelle passkey, mais l'ancienne reste
jusqu'à sa suppression en base. Prévoir un tel déplacement avant que des utilisateurs enregistrent des
passkeys.

### Bibliothèque

WebAuthn demande de lire du CBOR, des clés COSE et des attestations, donc on ne l'écrit pas à la main :
[`go-webauthn/webauthn`](https://github.com/go-webauthn/webauthn) v0.18.2 (BSD-3-Clause, maintenue, encore en
0.x : une version mineure peut casser l'API). Elle apporte `go-webauthn/x` (BSD), `fxamacker/cbor` (MIT,
utilisée aussi par les tests), `golang-jwt/jwt` (MIT), `google/go-tpm` (Apache-2.0), `go-viper/mapstructure`
(MIT), `tinylib/msgp` et `philhofer/fwd` (MIT) et `x448/float16` (MIT). `govulncheck` le 28/12/2026 : aucune
vulnérabilité atteinte par `authkit` ni par `server`.

La bibliothèque vérifie les signatures avec la bibliothèque standard de Go ; `authkit` ne fait aucune
cryptographie lui-même, et lui donne les défis et les identifiants d'utilisateur tirés de l'aléa du serveur.
Elle ne reçoit que des octets, jamais une requête HTTP.

## Secrets au repos

Un secret TOTP est chiffré par `identity` avec l'enveloppe de la plateforme (AES-256-GCM, une clé de données
par valeur) avant d'être stocké dans `totp_credentials`, avec la donnée additionnelle
`identity/totp/<user_id>` : un secret chiffré recopié sur un autre compte ne s'ouvre pas. L'identifiant de la
clé est stocké à côté.

La clé est `IDENTITY_TOTP_KEY`, 32 octets en base64 (`openssl rand -base64 32`). `identity` ne démarre pas
sans elle, et refuse hors développement la clé publique de `.env.example`. La garder à part de la base :
sans elle, chaque utilisateur enrôlé doit employer un code de secours et s'enrôler de nouveau. Aucun outil
ne change encore la clé.

## Vérifier

```sh
make -C authkit test
make -C server test
```

Les tests de `authkit/secondfactor` exécutent les appels ci-dessus sur un vrai PostgreSQL : mauvais code, pas
rejoué, un même code envoyé huit fois en même temps, secret recopié sur un autre compte ou modifié d'un
octet. Ceux de `server/internal/identity/app` enrôlent, confirment et retirent par `identity`, avec les
événements, et le test de conformité du gateway couvre chaque route et chaque erreur. Ceux d'`identity` enregistrent une passkey, refusent une mauvaise origine et une cérémonie utilisée ou expirée, et vérifient les événements ; `passkeysignin_test.go` connecte et réauthentifie avec une clé de sécurité virtuelle : mauvais défi, clé d'un autre compte, compteur qui recule, plus aucun code de secours. Les passkeys
sont testées avec un authentificateur virtuel : mauvaise origine, mauvais hôte ou mauvais défi, cérémonie
expirée ou rejouée, passkey d'un autre compte, compteur qui recule, vérification absente pour l'équipe. La connexion en deux étapes y est testée aussi
(`secondstep_test.go` : sans facteur, expiration, sixième essai, code réutilisé, concurrence).
