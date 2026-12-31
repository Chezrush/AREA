# Bibliothèque d'identité `authkit` : guide du développeur

_Traduction de [la page anglaise](../en/authkit.md), qui fait foi._

Comment brancher [`authkit/`](../../authkit) dans un service Go et comment s'en servir
([ADR 0027](adr/0027-identity-library.md)). Il s'adresse à qui construit le back-office par-dessus, et à qui
ajoute une fonctionnalité. Le comportement et les routes publiques de chaque domaine ont leur page :
[second facteur](second-factor.md), [mot de passe oublié](password-reset.md),
[rôles de la plateforme](platform-roles.md), [journal d'audit](audit-log.md) et
[fournisseurs de connexion](providers/sign-in.md).

## 1. Ce qu'elle fait, et ce qu'elle ne fait pas

| Domaine | Dans la bibliothèque | Absent |
| --- | --- | --- |
| Comptes | Inscription, confirmation de l'adresse, vérification de l'adresse et du mot de passe, réinitialisation d'un mot de passe oublié | Changement de mot de passe par un utilisateur connecté, changement d'adresse, désactivation, suppression, export |
| Sessions | Ouverture (produit ou back-office), validation, durées glissantes, fermeture, réauthentification | Liste des sessions, fermeture à la demande de toutes celles d'un compte |
| Second facteur | TOTP, codes de secours, passkeys, défi de connexion, premier enrôlement de l'équipe | Réinitialisation par un administrateur, passkey sans mot de passe |
| Rôles de la plateforme | Types, matrice des permissions, stockage des rôles | Toute route ou tout middleware qui les vérifie (#423) |
| Journal d'audit | Écriture, liste, export CSV | Purge ; rien ne l'écrit encore (#425) |
| Fournisseurs de connexion | Déclaration et découverte de Google et Microsoft | Les parcours de connexion (#527 à #530) |
| Événements | Outbox et envoi d'e-mail pour les changements de facteur et de mot de passe | Émetteurs de `factor_reset` et `role_changed` |

Elle n'a **ni handler HTTP, ni cookie, ni gRPC, ni variable d'environnement, ni limite de débit** : elle
rend des valeurs Go, et l'hôte fait le reste. Elle ne fait **aucune cryptographie** : le hachage des mots de
passe, l'aléa, les empreintes et le chiffrement viennent de l'hôte par des interfaces. La seule exception est
la vérification des codes et des signatures à l'intérieur de `pquerna/otp` et `go-webauthn/webauthn`.

Les rôles d'équipe ([ADR 0020](adr/0020-ownership-and-teams.md)) n'en font pas partie.

## 2. Paquets et règles de dépendance

| Paquet | Contenu |
| --- | --- |
| `authkit` | `New(Config)` : le registre des fournisseurs de connexion, et rien d'autre |
| `principal`, `access` | Qui appelle, rôles de la plateforme, permissions. **Sans base de données** |
| `password`, `verification`, `session` | Comptes, jetons à usage unique, sessions |
| `secondfactor`, `secondfactor/{totp,recovery,passkey}` | Défi de connexion et facteurs |
| `secondfactor/enrolment` | Première connexion d'un membre de l'équipe |
| `federation`, `providers/{google,microsoft}` | Fournisseurs de connexion ; `federation/federationtest` est le faux |
| `audit`, `events` | Journal d'audit, traitement de l'outbox |
| `storage`, `storage/postgres` | Interfaces, leur implémentation PostgreSQL et les migrations |

| Règle | Vérifiée par |
| --- | --- |
| `authkit` n'importe rien de `server/` | `authkit/boundary_test.go`, `depguard` dans `authkit/.golangci.yml` |
| `authkit` n'importe aucun paquet `crypto/` (sauf `crypto/tls`) ni `golang.org/x/crypto`, hors tests | `depguard` dans `authkit/.golangci.yml` |
| Seul `identity` importe toute la bibliothèque : lui seul accède aux données d'identité | règle `depguard` `authkit` dans `server/.golangci.yml` |
| `gateway`, `workflow`, `engine` et `connector` n'importent que `authkit/principal` et `authkit/access` | la même règle |
| Dans un service, `app` et `grpcapi` n'importent pas `authkit/storage/postgres` | règles de couches de `depguard` |
| `federation` et les fournisseurs n'importent ni `storage` ni `password` | `authkit/federation/federation_test.go` |

Une route du back-office dans `gateway` ne peut donc pas appeler `session` ou `audit` elle-même : elle
passe par `identity` en gRPC.

Le module s'utilise avec une directive `replace`, comme le fait `server/go.mod`
(`replace github.com/Chezrush/AREA/authkit => ../authkit`). Il demande Go 1.27 (il utilise le paquet `uuid`
de la bibliothèque standard). L'image du serveur le reçoit comme second contexte de build :
`docker build --build-context authkit=../authkit …`.

## 3. La brancher dans un service

`identity` est l'exemple qui fonctionne : `server/cmd/identity/main.go` et
`server/internal/identity/app/app.go`.

### 3.1 Ce que l'hôte fournit

| Interface | Méthodes | Utilisée par | Dans `identity` |
| --- | --- | --- | --- |
| `password.Secrets` | `HashPassword`, `VerifyPassword`, `NewToken`, `HashToken` | comptes | `app.Secrets`, sur `platform/crypto` (argon2id, SHA-256) |
| `verification.Secrets` | `NewToken`, `HashToken` | sessions, défis | le même |
| `recovery.Secrets` | `RandomBytes`, `HashToken` | TOTP, codes de secours, passkeys | le même |
| `enrolment.Secrets` | `NewToken`, `HashToken`, `RandomBytes` | enrôlement de l'équipe | le même |
| `totp.Cipher` | `Seal`, `Open`, `KeyID` | secrets TOTP au repos | `crypto.Envelope` (AES-256-GCM) |
| `password.Mailer` | `SendConfirmation`, `SendPasswordReset` | inscription, mot de passe oublié | `identity/mail` |
| `enrolment.Mailer` | `SendEnrolmentCode` | enrôlement de l'équipe | `identity/mail` |
| `events.Mailer` | `SendEvent` | traitement de l'outbox | `identity/mail` |
| `postgres.Queue` | `EnqueueTx(ctx, tx pgx.Tx, eventID)` | outbox | `identity/eventjobs`, sur `platform/queue` |
| `Clock` (une par paquet, même méthode) | `Now() time.Time` | presque tout | `clock.System` |
| `*http.Client` | | appels aux fournisseurs | `platform/egress` |
| `*slog.Logger` | | lignes de journal de sécurité | |

`HashToken` doit être SHA-256 : la base refuse une empreinte de session ou de confirmation qui ne fait pas
32 octets. Les erreurs d'un mailer sont journalisées ou conservées : elles **ne doivent pas nommer le
destinataire**.

### 3.2 Configuration

La bibliothèque ne lit aucune variable d'environnement : l'hôte passe des valeurs. Voici les variables
d'`identity` qui arrivent jusqu'à elle (`server/internal/identity/config.go` et `signin.go`).

| Variable | Défaut | Va dans |
| --- | --- | --- |
| `IDENTITY_CONFIRMATION_TTL` | `24h` (au moins) | `password.Settings.ConfirmationTTL` |
| `IDENTITY_PASSWORD_RESET_TTL` | `1h` (au moins `1m`) | `password.Settings.ResetTTL` |
| `IDENTITY_PASSWORD_RESET_URL` | `http://localhost:8080/reset-password` | le mailer de l'hôte, qui construit le lien |
| `IDENTITY_SMTP_TIMEOUT` | `5s` | `SendTimeout` des comptes, de l'enrôlement et des événements |
| `IDENTITY_HASH_CONCURRENCY` | `4` | `password.Settings.HashConcurrency` |
| `IDENTITY_SESSION_IDLE_TTL` / `_MAX_TTL` | `720h` / `2160h` | `session.Settings.User` |
| `IDENTITY_BACKOFFICE_SESSION_IDLE_TTL` / `_MAX_TTL` | `30m` / `8h` | `session.Settings.BackOffice` |
| `IDENTITY_REAUTH_WINDOW` | `10m` | `session.NewReauthentication` |
| `IDENTITY_TOTP_KEY` | aucun, obligatoire | `totp.Cipher` ; 32 octets en base64 |
| `IDENTITY_WEBAUTHN_RP_ID` | `localhost` | `passkey.RelyingParty.ID` |
| `IDENTITY_WEBAUTHN_RP_NAME` | `AREA` | `passkey.RelyingParty.Name` |
| `IDENTITY_WEBAUTHN_ORIGINS` | `http://localhost:8080` | `passkey.RelyingParty.Origins` |
| `IDENTITY_EVENT_MAX_ATTEMPTS` / `_CONCURRENCY` | `15` / `2` | la file d'événements de l'hôte |
| `IDENTITY_GOOGLE_*`, `IDENTITY_MICROSOFT_*`, `IDENTITY_PROVIDER_*` | voir [fournisseurs de connexion](providers/sign-in.md) | `authkit.Config` |

L'émetteur TOTP n'est pas une variable : `identity` passe `"AREA"`. `Origins` accepte aussi l'origine d'une
application Android, `android:apk-key-hash:<SHA-256 de son certificat, en base64url>`, à côté d'au moins une
origine web ; une application iOS envoie l'origine `https` et n'a pas besoin d'entrée
([passkeys mobiles](mobile/passkeys.md)).

**La bibliothèque ne valide que la *relying party* et les fournisseurs.** Une durée nulle donne des sessions
mortes, et `HashConcurrency: 0` bloque toute opération sur un mot de passe jusqu'à l'échec
`password.ErrBusy` : validez vos réglages, comme le fait `Config.Validate` d'`identity`.

Fixé dans le code, non configurable :

| Limite | Valeur |
| --- | --- |
| Adresse / mot de passe / clé d'idempotence | 254 / 12 à 128 / 255 caractères |
| Défi de connexion | 5 minutes, 5 essais |
| TOTP | SHA-1, 6 chiffres, pas de 30 s, un pas avant et un après |
| Réinitialisation du mot de passe | un lien par compte, à usage unique ; 32 e-mails préparés à la fois |
| Codes de secours | 10 par jeu |
| Cérémonie de passkey / nom / réponse | 5 minutes / 64 caractères / 64 Kio |
| Enrôlement de l'équipe | 10 minutes par étape, 5 codes essayés, un e-mail par minute et 5 par heure |

### 3.3 Stockage et migrations

`postgres.New(pool)` rend un seul `*postgres.Store`, qui implémente toutes les interfaces de stockage de la
bibliothèque. Les migrations goose sont dans `migrations.FS` (`authkit/storage/postgres/migrations`). Les
tables ne sont pas qualifiées par un schéma : elles vont dans le `search_path` du rôle, le schéma
`identity` sur la pile (`deploy/compose/db-init.sh`).

```go
func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer func() { _ = db.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		return err
	}
	_, err = provider.Up(ctx)
	return err
}
```

- `identity` réunit ces fichiers avec ses propres tables de file
  (`server/internal/identity/store/migrations`) et lance `identity migrate`. Les numéros de version doivent
  rester uniques sur les deux ensembles.
- Les migrations d'audit et de statistiques donnent des droits aux rôles `identity_retention` et `grafana`
  **seulement s'ils existent** : créez-les avant de migrer, comme le fait `db-init`.
- Une nouvelle table ou colonne est une nouvelle migration ici, puis `make -C authkit generate` pour le code
  sqlc.

### 3.4 Ordre de construction

Le store, puis les comptes et les sessions, puis les facteurs, puis ce qui les utilise. `Secrets`, `Mailer`
et `Host` ci-dessous sont les vôtres : la somme des interfaces de 3.1.

```go
const sendTimeout = 5 * time.Second

// 1. Storage. WithOutbox returns a new store: pass that one everywhere.
store := postgres.New(pool).WithOutbox(postgres.NewOutbox(host.Queue))

// 2. Accounts and sessions.
accounts := password.New(store, host.Secrets, host.Mailer, host.Clock, password.Settings{
	ConfirmationTTL: 24 * time.Hour,
	ResetTTL:        time.Hour,
	SendTimeout:     sendTimeout,
	HashConcurrency: 4, // never 0: no password could be hashed
}, host.Logger)
sessions := session.New(store, host.Secrets, host.Clock, session.Settings{
	User:       session.Lifetimes{Idle: 30 * 24 * time.Hour, Max: 90 * 24 * time.Hour},
	BackOffice: session.Lifetimes{Idle: 30 * time.Minute, Max: 8 * time.Hour},
})
reauth := session.NewReauthentication(sessions, store, 10*time.Minute)

// 3. Second factor: the factors first, then what uses them.
authenticator := totp.New(store, host.Cipher, host.Secrets, host.Clock, "AREA", host.Logger)
codes := recovery.New(store, host.Secrets, host.Clock, host.Logger)
passkeys, err := passkey.New(passkey.RelyingParty{
	ID: "localhost", Name: "AREA", Origins: []string{"http://localhost:8080"},
}, store, host.Secrets, host.Clock, host.Logger)
if err != nil {
	return nil, err
}
second := secondfactor.New(store, sessions, host.Secrets, host.Clock, host.Logger,
	secondfactor.TOTP(authenticator), secondfactor.Passkeys(passkeys), secondfactor.RecoveryCodes(codes))
enrolments := enrolment.New(store, authenticator, sessions, host.Secrets, host.Mailer, host.Clock,
	sendTimeout, host.Logger)

// 4. Events and audit log.
handler := events.NewHandler(store, host.Mailer, host.Clock, sendTimeout)
auditLog := audit.New(store, host.Clock)
```

`Language` de `password.Settings` est laissé à nil ici : le compte garde alors la langue par défaut de la
base. `identity` passe `lang.Normalize`.

Les e-mails de réinitialisation partent en arrière-plan : à l'arrêt, une fois qu'il n'arrive plus de requêtes,
appelez `accounts.Wait()` **avant** de fermer le pool.

Les fournisseurs se construisent à part. `HTTPClient` est obligatoire même sans fournisseur, et rien n'est
appelé au démarrage :

```go
library, err := authkit.New(authkit.Config{
	Providers:  []authkit.Provider{google.New(id, federation.NewSecret(secret))},
	HTTPClient: client,
})
// library.Federation.IDs()
```

### 3.5 Événements et livraison de l'outbox

Un événement est écrit **dans la transaction de son changement**, avec son job : un changement annulé n'émet
rien. Il faut les deux :

1. un store construit avec `WithOutbox` (sans lui, les changements ne sont pas signalés, sans erreur) ;
2. une `postgres.Queue` dont le job appelle `handler.Handle(ctx, eventID)` et **réessaie en cas d'erreur**.

`Handle` envoie l'e-mail et marque l'événement traité. La livraison a lieu au moins une fois : un e-mail peut
donc partir deux fois. Un événement d'un compte supprimé, ou déjà traité, est ignoré. Les événements émis
aujourd'hui sont `factor_enabled`, `factor_disabled`, `passkey_added`, `passkey_removed` et `password_changed`. `factor_reset` et
`role_changed` sont définis et traités, mais rien ne les émet. Un nouveau type demande sa constante, son cas
dans `Event.Validate`, une migration de la contrainte `ck_outbox_events_kind` et son e-mail.

## 4. Tâches

Les extraits utilisent les valeurs construites plus haut. Ils omettent ce que l'hôte doit ajouter : le
décodage des entrées, les limites de débit et la traduction des erreurs
([section 5](#5-les-erreurs-à-traduire-en-http)).

### 4.1 Comptes et mots de passe

```go
_, err := accounts.Register(ctx, password.Registration{
	Email: email, Password: pw, IdempotencyKey: key, Locale: "fr",
})
if invalid, ok := errors.AsType[password.ValidationError](err); ok {
	_ = invalid[0].Field  // "email" or "password"
	_ = invalid[0].Reason // "required", "format", "too_short", "too_long" or "taken"
}

// Later, with the token of the e-mail and the password again.
err = accounts.ConfirmEmail(ctx, token, pw)

user, err := accounts.Authenticate(ctx, email, pw)
```

- Une inscription remplace un compte jamais confirmé. Si l'e-mail ne peut pas partir, aucun compte ne reste
  (`ErrEmailNotSent`).
- `Authenticate` rend la même erreur `ErrWrongCredentials` pour une adresse inconnue et un mauvais mot de
  passe, après le même travail de hachage. Elle ne limite pas les essais : c'est à l'hôte.
- `Authenticate` n'ouvre **aucune session**. Suivez le parcours ci-dessous.

**Mot de passe oublié** ([routes et limites](password-reset.md)) :

```go
// Always answers the same, before looking for the account.
err := accounts.RequestPasswordReset(ctx, email, "fr")
// Later, with the token of the link.
user, err := accounts.ResetPassword(ctx, token, newPassword) // opens no session
```

- `RequestPasswordReset` ne rend qu'une `ValidationError` (une valeur qu'aucun compte ne peut avoir). Une
  adresse inconnue, un compte non confirmé et un compte d'équipe sans TOTP ne reçoivent aucun e-mail ; un
  envoi qui échoue est journalisé, pas rendu.
- `ResetPassword` ferme toutes les sessions, les défis de connexion et d'enrôlement et les cérémonies en
  attente du compte, et garde ses seconds facteurs. Elle rend `ErrInvalidResetToken` pour un jeton inconnu,
  expiré, remplacé ou utilisé.
- Comme une réinitialisation peut avoir lieu pendant qu'on se connecte avec l'ancien mot de passe, appelez
  `accounts.Unchanged` après avoir ouvert ce que le mot de passe a donné (4.2).
- Aucun des deux appels ne limite les essais : c'est à l'hôte.

### 4.2 Connexion

```mermaid
flowchart TD
    A[accounts.Authenticate] -->|erreur| X[Refusé]
    A --> B{"enrolments.Required :<br/>équipe sans TOTP confirmé ?"}
    B -->|oui| C[enrolments.Start : code par e-mail]
    C --> D[enrolments.Begin : secret TOTP]
    D --> E["enrolments.Confirm : codes de secours<br/>et session à deux étapes"]
    B -->|non| F{second.Challenge}
    F -->|nil : aucun facteur| G[sessions.Open : une étape]
    F -->|défi| H["second.Complete : totp,<br/>passkey ou recovery_code"]
    H -->|ErrRefused| H
    H -->|ErrChallengeExpired| A
    H --> I[Session à deux étapes]
```

Les fonctions `answer…` sont les vôtres : elles écrivent la réponse.

**L'ordre compte** : demandez `enrolments.Required` d'abord, sinon un membre de l'équipe sans TOTP qui a une
passkey reçoit un défi ordinaire au lieu de l'enrôlement, et celui qui n'a aucun facteur reçoit une session
refusée dès son premier usage.

```go
user, err := accounts.Authenticate(ctx, email, pw)
if err != nil {
	return err
}
const backOffice = false // true only on the sign-in route of the back-office
// Staff without TOTP first: they get no session and no ordinary second step.
mustEnroll, err := enrolments.Required(ctx, user.ID)
if err != nil {
	return err
}
if mustEnroll {
	challenge, err := enrolments.Start(ctx, user, backOffice) // e-mails a 6-digit code
	if err != nil {
		return err
	}
	return answerEnrolment(challenge) // its Token
}
// nil: no second factor. For the back-office it is never nil without an error.
challenge, err := second.Challenge(ctx, user.ID, backOffice)
if err != nil {
	return err // session.ErrBackOfficeRefused: answer as for a wrong password
}
if challenge != nil {
	if err := accounts.Unchanged(ctx, user); err != nil { // the password was not reset meanwhile
		return err
	}
	return answerSecondStep(challenge) // Token, Methods, ExpiresAt
}
opened, err := sessions.Open(ctx, session.Opening{UserID: user.ID})
if err != nil {
	return err
}
if err := accounts.Unchanged(ctx, user); err != nil {
	return errors.Join(err, sessions.Close(ctx, opened.Token))
}
return answerSession(opened) // opened.Token is not stored and cannot be read again
```

**Connexion au back-office** : le même parcours avec `backOffice` à vrai. Il se demande à l'étape du mot de
passe seulement, le défi l'enregistre, et la session qui termine la connexion le reprend : `Complete` et
`enrolments.Confirm` rendent `done.BackOffice`. Seul un compte d'équipe qui passe la seconde étape en obtient
une. Répondez à tout autre compte comme pour un mauvais mot de passe, `password.ErrNotConfirmed` compris,
comme le fait `identity` (`server/internal/identity/app/session.go`).

### 4.3 Sessions, durées et réauthentification

```go
live, err := sessions.Validate(ctx, token) // session.ErrNoSession; also records the use
// live.User, live.Level, live.SecondFactor, live.BackOffice, live.Roles, live.ExpiresAt
err = sessions.Close(ctx, token) // closing again succeeds
```

- Le jeton est opaque ; le store n'en garde que l'empreinte. Il n'y a pas de cache : une session fermée
  s'arrête à la requête suivante.
- Une session se termine après `Idle` sans usage, et au plus tard `Max` après son ouverture.
  `Opening.BackOffice` choisit la seconde paire de durées et reste attaché à la session.
- `Level` vaut `session.OneStep` ou `session.TwoSteps`.
- Une session d'un compte qui a un rôle de plateforme ne compte que si elle a deux étapes et que le compte a
  un TOTP confirmé. Une session back-office demande deux étapes (`Open` rend `ErrBackOfficeRefused` sans
  elles) et ne compte que tant que le compte a un rôle. Sinon `Validate` rend `ErrNoSession`.

Avant une action sensible, demandez une preuve récente. L'ouverture de la session en est une.

```go
_, err := reauth.RequireRecent(ctx, token)
if errors.Is(err, session.ErrReauthenticationRequired) {
	// ask for the password, then:
	_, err = reauth.Reauthenticate(ctx, token, accounts.Proof(pw))
}
```

Une passkey la donne aussi :

```go
ceremony, err := passkeys.BeginReauthentication(ctx, userID, token)
// browser: navigator.credentials.get with ceremony.Options; answer = its JSON
_, err = reauth.Reauthenticate(ctx, token, passkeys.Reauthentication(token, answer))
```

`session.Proof` tient en une méthode, `Verify(ctx, user)`. Le mot de passe et la passkey l'implémentent ; un
code TOTP non. Pour écrire et ouvrir une session dans une même transaction, utilisez `sessions.In(tx)` avec
un `storage.SessionCreator`.

### 4.4 Rôles, permissions, et garder une route d'administration

Les rôles et la matrice sont dans [rôles de la plateforme](platform-roles.md). Trois vérifications, toutes
des fonctions pures :

| Appel | Question |
| --- | --- |
| `access.Can(who, permission)` | Ces rôles permettent-ils cela ? |
| `access.CheckAccountAction(actor, target, permission)` | Cet acteur peut-il l'exercer sur **ce compte** ? |
| `access.CheckRoleChange(actor, target, role)` | Cet acteur peut-il donner ou retirer ce rôle ? |

**Aucune route ne vérifie un rôle aujourd'hui** (#423). La bibliothèque et `identity` ont ce qu'il faut à la
garde ; voici la recette.

1. **Route de connexion du back-office** (`gateway`) : appeler `Login` avec `back_office: true`, posé par la
   route, jamais par une valeur du client.
2. **Cookie** : `CompleteSecondStep` et `ConfirmStaffEnrolment` répondent `back_office`. Mettez un tel jeton
   dans un cookie du seul back-office, et vérifiez le marqueur sur **toutes** les routes qui ouvrent une
   session, les existantes comprises, pour qu'un jeton back-office ne devienne jamais le cookie du produit, ni
   l'inverse.
3. **Garde** : appeler `ValidateSession`, puis exiger le marqueur, le niveau d'assurance et la permission :

```go
// In gateway: res is the ValidateSession answer for the token of the back-office cookie.
func staffOnly(res *identityv1.ValidateSessionResponse, permission access.Permission) (principal.Principal, error) {
	id, err := uuid.Parse(res.GetUser().GetId())
	if err != nil {
		return principal.Principal{}, err
	}
	who := principal.Principal{UserID: id}
	for _, role := range res.GetPlatformRoles() {
		who.Roles = append(who.Roles, principal.Role(role))
	}
	// gateway may not import authkit/session: 2 is session.TwoSteps.
	if !res.GetBackOffice() || res.GetAssuranceLevel() != 2 || !access.Can(who, permission) {
		return who, access.ErrForbidden
	}
	return who, nil
}
```

4. **Les routes du produit** doivent refuser une session qui répond `back_office` : aujourd'hui `gateway`
   ignore le marqueur sur ces routes.
5. **Action sur un compte** : `gateway` ne peut pas lire les rôles de la cible, c'est donc `identity` qui le
   fait, dans un nouvel appel qui reçoit le jeton de session :

```go
// In identity: the change on one account checks again, with what only identity knows.
live, err := sessions.Validate(ctx, token)
if err != nil {
	return err // session.ErrNoSession
}
actor := principal.Principal{UserID: live.User.ID, Roles: live.Roles}
if !live.BackOffice || live.Level != session.TwoSteps {
	return access.ErrForbidden
}
if _, err := reauth.RequireRecent(ctx, token); err != nil { // sensitive actions
	return err
}
held, err := store.Roles(ctx, target)
if err != nil {
	return err
}
// CheckAccountAction includes Can(actor, permission).
err = access.CheckAccountAction(actor, principal.Principal{UserID: target, Roles: held},
	access.AccountsModerate)
if err != nil {
	return err
}
// ... the change itself, then the audit entry (4.8)
```

6. **Erreurs** : traduire `access.ErrForbidden` en `403` et noter le refus dans le journal d'audit
   (`Outcome: audit.Denied`).

Changer les rôles suit la même logique, avec `CheckRoleChange` : le store ne décide rien, vérifiez donc
d'abord.

```go
err := access.CheckRoleChange(actor, principal.Principal{UserID: target, Roles: held}, principal.Support)
if err != nil {
	return err
}
dropped, err := store.GrantRole(ctx, storage.StaffRole{
	UserID: target, Role: principal.Support, GrantedBy: actor.UserID, GrantedAt: now,
})
```

- `GrantRole` et `TransferOwner` rendent un `storage.Dropped`. Un nouveau rôle met fin aux sessions du
  compte ; un **premier** rôle retire aussi son TOTP, ses codes de secours, ses passkeys et ses défis en
  attente. Dites-le à la personne qui l'attribue.
- `RemoveRole` ne ferme aucune session, mais `Validate` lit les rôles à chaque appel : une session
  back-office cesse de compter avec le dernier rôle.
- Le titulaire se fixe en ligne de commande seulement
  ([rôles de la plateforme](platform-roles.md#ligne-de-commande)).

### 4.5 Second facteur

Routes, limites et règles : [second facteur](second-factor.md). **Demandez une réauthentification récente
(`reauth.RequireRecent`) avant chaque changement ci-dessous** : la bibliothèque ne le fait pas.

```go
app, err := authenticator.Start(ctx, user.ID, user.Email) // app.URI, app.Secret: shown once
recoveryCodes, err := authenticator.Confirm(ctx, user.ID, code) // ten codes, shown once

ceremony, err := passkeys.BeginRegistration(ctx, user, token) // browser: navigator.credentials.create
registered, err := passkeys.FinishRegistration(ctx, user.ID, token, name, answer)

list, err := passkeys.List(ctx, user.ID)
err = passkeys.Rename(ctx, user.ID, registered.Passkey.ID, "Laptop")
err = passkeys.Delete(ctx, user.ID, registered.Passkey.ID)

newCodes, err := codes.Regenerate(ctx, user.ID) // the old ones stop working
err = authenticator.Disable(ctx, user.ID)       // totp.ErrStaffFactor for staff
```

`registered.RecoveryCodes` n'est rempli que si la passkey est le premier facteur du compte.

La seconde étape d'un défi, avec un code ou une passkey :

```go
done, err := second.Complete(ctx, challenge, session.TOTP, secondfactor.Proof{Code: code})
// or session.RecoveryCode, with the same field
// done.Token, done.ExpiresAt, done.User, done.SecondFactor

user, err := second.Pending(ctx, challenge) // not counted as an attempt
ceremony, err := passkeys.BeginSecondStep(ctx, user.ID, challenge)
// browser: navigator.credentials.get
done, err = second.Complete(ctx, challenge, session.Passkey, secondfactor.Proof{Assertion: answer})
```

- Chaque `Complete` sur un défi vivant compte comme un essai, accepté ou non.
- Savoir si un compte doit passer une seconde étape se demande à `second.Required`, jamais à `passkeys.List`
  ou `authenticator.Status` seuls.
- Un code de secours de l'équipe n'est pas une seconde étape : il rouvre seulement un enrôlement
  (`authenticator.Reopen`). Aucune route n'appelle encore `Reopen`.
- `authenticator.Confirm` et `Verify`, comme les appels de passkeys, ne limitent pas les essais : c'est à
  l'hôte.

**Ajouter une méthode.** Implémentez `secondfactor.Method` et donnez-la à `secondfactor.New`, dans l'ordre où
les clients doivent la proposer :

| Méthode | Contrat |
| --- | --- |
| `Name()` | Le nom envoyé aux clients et enregistré dans la session |
| `Enrolled(ctx, userID)` | Si le compte peut l'utiliser maintenant |
| `Pass(ctx, userID, proof, open)` | Vérifier la preuve, puis appeler `open` une fois. Rendre `secondfactor.ErrRefused` en cas de refus. Passer votre transaction à `open` si la preuve doit être consommée avec la session, sinon `nil` |

Le défi ne change pas, mais il faut aussi : ajouter un champ à `secondfactor.Proof` si `Code` et `Assertion`
ne conviennent pas ; migrer la contrainte `ck_sessions_second_factor_method`, qui n'admet que `totp`,
`passkey` et `recovery_code` ; étendre `HasSecondFactor` si la méthode est un facteur à part entière ; ajouter
son entrée au contrat d'API.

### 4.6 Enrôlement de l'équipe

Comportement et limites : [second facteur](second-factor.md), la première connexion d'un membre de l'équipe.
Après `enrolments.Start` (4.2) :

```go
app, err := enrolments.Begin(ctx, challenge, emailCode) // the TOTP secret, once
done, err := enrolments.Confirm(ctx, challenge, appCode)
// done.Token (session of two steps, done.BackOffice) and done.RecoveryCodes, once
```

`Start` envoie l'e-mail pendant l'appel (pas d'outbox). Une `HeldError` dit dans `RetryAfter` combien de temps
attendre. La limite de 5 essais ne porte que sur le code reçu par e-mail : bornez dans l'hôte les codes de
l'application essayés à `Confirm`.

### 4.7 Fournisseurs de connexion externes

**Les parcours ne sont pas construits** : demande d'autorisation, échange du code, vérification du jeton
d'identité et liaison au compte (#527 à #530). Il existe `federation.Provider`, `Registry` (`IDs`,
`Provider`, `Discover`) et la vérification de l'émetteur de chaque fournisseur. Configuration, règles et
ajout d'un fournisseur : [fournisseurs de connexion](providers/sign-in.md).

### 4.8 Journal d'audit

Champs, protection et limites : [journal d'audit](audit-log.md). `audit` ne vérifie pas qui appelle :
demandez d'abord `access.AuditRead`.

```go
_, err := auditLog.Record(ctx, audit.Entry{
	Actor: actor.UserID, Subject: target, Operation: "admin.users.disable",
	Outcome: audit.Succeeded, RequestID: requestID,
})

page, err := auditLog.List(ctx, audit.Filter{Subject: target}, cursor, 0) // 0: 20 entries
// page.Entries, page.Next
err = auditLog.Export(ctx, actor.UserID, requestID, audit.Filter{Subject: target}, w) // CSV
```

Pour qu'une entrée n'existe que si le changement est validé :

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	// ... the change, in tx ...
	entry.OccurredAt = now
	_, err := postgres.AppendAuditTx(ctx, tx, entry)
	return err
})
```

Mettez `NoActor: true` quand aucun compte n'a agi. `Operation` et `Target` n'acceptent ni espace ni `@`.

## 5. Les erreurs à traduire en HTTP

Testez avec `errors.Is` (les erreurs sont enveloppées), et avec `errors.AsType` pour
`password.ValidationError` et `enrolment.HeldError`. Les statuts et codes ci-dessous sont ceux d'`identity`
(`server/internal/identity/app/errors.go`, `passkeys.go`, `passkeysignin.go`). Toute autre erreur est une
`500`.

| Erreur de la bibliothèque | HTTP | Code d'API |
| --- | --- | --- |
| `password.ValidationError` | 422 | un code par champ invalide |
| `password.ErrKeyTooLong` | 422 | `request.validation_failed` |
| `password.ErrKeyReused`, `ErrInProgress` | 409 | `idempotency.key_reused`, `idempotency.in_progress` |
| `password.ErrInvalidToken` | 422 | `auth.invalid_confirmation_token` |
| `password.ErrWrongCredentials` ; `session.ErrBackOfficeRefused` à la connexion | 401 | `auth.invalid_credentials` |
| `password.ErrInvalidResetToken` | 422 | `auth.invalid_reset_token` |
| `password.ErrNotConfirmed` | 403 | `auth.email_not_confirmed` |
| `password.ErrBusy`, `ErrEmailNotSent` ; `enrolment.ErrCodeNotSent` | 503 | `server.unavailable` |
| `session.ErrNoSession` | 401 | `auth.unauthenticated` |
| `session.ErrReauthenticationRequired` | 403 | `auth.reauthentication_required` |
| `secondfactor.ErrChallengeExpired` ; `enrolment.ErrExpired` | 401 | `auth.challenge_expired` |
| `secondfactor.ErrRefused`, `totp.ErrInvalidCode` ; `enrolment.ErrWrongCode` | 401 | `auth.invalid_second_step` |
| `totp.ErrAlreadyEnabled` | 409 | `auth.factor_already_enabled` |
| `totp.ErrNotEnrolled` ; `enrolment.ErrNotStarted` | 409 | `auth.enrolment_not_started` |
| `totp.ErrNotEnabled`, `recovery.ErrNotEnabled` | 409 | `auth.factor_not_enabled` |
| `totp.ErrStaffFactor`, `passkey.ErrStaffNeedsTOTP` | 403 | `auth.factor_required` |
| `enrolment.HeldError` | 429 + `Retry-After` | `auth.rate_limited` |
| `passkey.ErrNoCeremony` (enregistrement) | 409 | `auth.enrolment_not_started` |
| `passkey.ErrRejected` (enregistrement) | 422 | `auth.passkey_rejected` |
| `passkey.ErrRejected` et `ErrCloned` (connexion, réauthentification) | 401 | `auth.invalid_second_step` |
| `passkey.ErrNoPasskey` | 401 à la connexion, 409 à la réauthentification | `auth.invalid_second_step`, `auth.factor_not_enabled` |
| `passkey.ErrAlreadyRegistered` | 409 | `auth.passkey_already_registered` |
| `passkey.ErrNotFound` | 404 | `auth.passkey_not_found` |
| `passkey.ErrName` | 422 | champ `/name` invalide |

Non traduites, car aucune route ne les atteint : `access.ErrForbidden` (à rendre en 403), `audit.ErrInvalid`
(en 422), `totp.ErrNotStaff`, `recovery.ErrStaff`, `storage.ErrOwnerExists` et les erreurs de `federation`.

## 6. Tester

```sh
make -C authkit test    # real PostgreSQL through testcontainers: Docker is needed
make -C authkit check   # generated code, lint, tests, vulnerabilities
```

Pour tester un hôte :

- **Base de données** : un vrai PostgreSQL 18 migré avec `migrations.FS`. L'aide `authkit/internal/pgtest`
  est interne ; le serveur a la sienne, `server/internal/platform/pgtest`.
- **Horloge** : n'importe quel `Now()` ; `clock.Fake` du serveur n'avance que sur ordre, ce qui permet de
  tester l'expiration.
- **Secrets** : les vrais dans le serveur. Dans `authkit`, les tests utilisent de petits substituts (voir
  `secondfactor/passkey/passkey_test.go`).
- **Fournisseurs** : `federationtest.New(t)` sert un faux fournisseur ; donnez son `HTTPClient()` à
  `authkit.Config`. Aucun test n'en appelle un vrai.
- **Passkeys** : les tests utilisent un authentificateur virtuel écrit dans des fichiers de test
  (`secondfactor/passkey/authenticator_test.go`), qui n'est pas exporté.

## 7. Ce qui manque

- Back-office : aucune route de connexion ni cookie publics (#423, #424), aucune garde et aucune route
  d'administration (4.4). Le jeton interne ne porte pas les rôles : seuls `gateway`, par `ValidateSession`, et
  `identity` les connaissent.
- Comptes : aucun changement de mot de passe ou d'adresse par un utilisateur connecté, ni désactivation,
  suppression ou export, alors que des permissions comme `accounts.moderate` et `accounts.erase` existent.
- Aucune réinitialisation d'un second facteur, alors que `accounts.reset_second_factor` et l'événement
  `factor_reset` existent. Un membre de l'équipe qui a perdu son téléphone ne peut pas revenir par l'API.
- Aucun écran client ne gère l'application d'authentification (#508, #512) ni n'enrôle l'équipe (#313). Les
  passkeys ont des écrans sur le web et dans l'application ; ceux de l'application n'ont pas été essayés sur
  un appareil et iOS n'est pas construit ([passkeys mobiles](mobile/passkeys.md)). Le lien d'une
  réinitialisation de mot de passe ouvre la page web, pas l'application.
- Connexion avec un fournisseur (#527 à #530) et passkey sans mot de passe (#507).
- Journal d'audit : rien ne l'écrit, rien ne le purge (#425).
- Aucune rotation de la clé TOTP.
- Les paquets `team`, `admin`, `apikey`, `lifecycle` et `protect` nommés dans l'ADR 0027 n'existent pas.
