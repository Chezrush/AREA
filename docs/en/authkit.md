# Identity library `authkit`: developer guide

How to wire [`authkit/`](../../authkit) into a Go service and how to use it
([ADR 0027](adr/0027-identity-library.md)). It is for whoever builds the back-office on top of it, and for
anyone adding a feature. The behaviour and the public routes of each area have their own pages:
[second factor](second-factor.md), [forgotten password](password-reset.md),
[platform roles](platform-roles.md), [audit log](audit-log.md) and [sign-in providers](providers/sign-in.md).

## 1. What it does, and what it does not

| Area | In the library | Not there |
| --- | --- | --- |
| Accounts | Registration, e-mail confirmation, check of email and password, reset of a forgotten password | Change of password by a signed-in user, e-mail change, disabling, deletion, export |
| Sessions | Opening (product or back-office), validation, sliding lifetimes, closing, re-authentication | Listing sessions, closing all those of an account on request |
| Second factor | TOTP, recovery codes, passkeys, login challenge, first staff enrollment | Reset by an administrator, passkey without password |
| Platform roles | Types, permission matrix, storage of the roles | Any route or middleware that checks them (#423) |
| Audit log | Write, list, CSV export | Purge; nothing writes to it yet (#425) |
| Sign-in providers | Declaration and discovery of Google and Microsoft | The sign-in flows (#527 to #530) |
| Events | Outbox and e-mail handler for factor and password changes | Emitters of `factor_reset` and `role_changed` |

It has **no HTTP handler, no cookie, no gRPC, no environment variable and no rate limit**: it returns Go
values, and the host does the rest. It also **does no cryptography**: password hashing, randomness, digests
and encryption come from the host through interfaces. The one exception is the code and signature checks
inside `pquerna/otp` and `go-webauthn/webauthn`.

Team roles ([ADR 0020](adr/0020-ownership-and-teams.md)) are not part of it.

## 2. Packages and dependency rules

| Package | Content |
| --- | --- |
| `authkit` | `New(Config)`: the registry of the sign-in providers, and nothing else |
| `principal`, `access` | Who calls, platform roles, permissions. **No database** |
| `password`, `verification`, `session` | Accounts, one-time tokens, sessions |
| `secondfactor`, `secondfactor/{totp,recovery,passkey}` | Login challenge and factors |
| `secondfactor/enrolment` | First sign-in of a staff member |
| `federation`, `providers/{google,microsoft}` | Sign-in providers; `federation/federationtest` is the fake one |
| `audit`, `events` | Audit log, outbox handler |
| `storage`, `storage/postgres` | Interfaces, their PostgreSQL implementation and the migrations |

| Rule | Checked by |
| --- | --- |
| `authkit` imports nothing from `server/` | `authkit/boundary_test.go`, `depguard` in `authkit/.golangci.yml` |
| `authkit` imports no `crypto/` package (except `crypto/tls`) nor `golang.org/x/crypto`, tests aside | `depguard` in `authkit/.golangci.yml` |
| Only `identity` imports the whole library: it alone reaches the identity data | `depguard` rule `authkit` in `server/.golangci.yml` |
| `gateway`, `workflow`, `engine` and `connector` import only `authkit/principal` and `authkit/access` | the same rule |
| In a service, `app` and `grpcapi` do not import `authkit/storage/postgres` | `depguard` layer rules |
| `federation` and the providers import neither `storage` nor `password` | `authkit/federation/federation_test.go` |

So a back-office route in `gateway` cannot call `session` or `audit` itself: it asks `identity` through
gRPC.

The module is used with a `replace` directive, as `server/go.mod` does
(`replace github.com/Chezrush/AREA/authkit => ../authkit`). It needs Go 1.27 (it uses the `uuid` package of
the standard library). The server image gets it as a second build context:
`docker build --build-context authkit=../authkit …`.

## 3. Wiring it into a service

`identity` is the working example: `server/cmd/identity/main.go` and
`server/internal/identity/app/app.go`.

### 3.1 What the host provides

| Interface | Methods | Used by | In `identity` |
| --- | --- | --- | --- |
| `password.Secrets` | `HashPassword`, `VerifyPassword`, `NewToken`, `HashToken` | accounts | `app.Secrets`, over `platform/crypto` (argon2id, SHA-256) |
| `verification.Secrets` | `NewToken`, `HashToken` | sessions, challenges | the same |
| `recovery.Secrets` | `RandomBytes`, `HashToken` | TOTP, recovery codes, passkeys | the same |
| `enrolment.Secrets` | `NewToken`, `HashToken`, `RandomBytes` | staff enrollment | the same |
| `totp.Cipher` | `Seal`, `Open`, `KeyID` | TOTP secrets at rest | `crypto.Envelope` (AES-256-GCM) |
| `password.Mailer` | `SendConfirmation`, `SendPasswordReset` | registration, forgotten password | `identity/mail` |
| `enrolment.Mailer` | `SendEnrolmentCode` | staff enrollment | `identity/mail` |
| `events.Mailer` | `SendEvent` | outbox handler | `identity/mail` |
| `postgres.Queue` | `EnqueueTx(ctx, tx pgx.Tx, eventID)` | outbox | `identity/eventjobs`, over `platform/queue` |
| `Clock` (one per package, same method) | `Now() time.Time` | almost everything | `clock.System` |
| `*http.Client` | | calls to the providers | `platform/egress` |
| `*slog.Logger` | | security log lines | |

`HashToken` must be SHA-256: the database refuses a session or confirmation digest that is not 32 bytes long.
The errors of a mailer are logged or kept, so they **must not name the recipient**.

### 3.2 Configuration

The library reads no environment: the host passes values. These are the variables of `identity` that reach
it (`server/internal/identity/config.go` and `signin.go`).

| Variable | Default | Goes to |
| --- | --- | --- |
| `IDENTITY_CONFIRMATION_TTL` | `24h` (at least that) | `password.Settings.ConfirmationTTL` |
| `IDENTITY_PASSWORD_RESET_TTL` | `1h` (at least `1m`) | `password.Settings.ResetTTL` |
| `IDENTITY_PASSWORD_RESET_URL` | `http://localhost:8080/reset-password` | the mailer of the host, which builds the link |
| `IDENTITY_SMTP_TIMEOUT` | `5s` | `SendTimeout` of accounts, enrollment and events |
| `IDENTITY_HASH_CONCURRENCY` | `4` | `password.Settings.HashConcurrency` |
| `IDENTITY_SESSION_IDLE_TTL` / `_MAX_TTL` | `720h` / `2160h` | `session.Settings.User` |
| `IDENTITY_BACKOFFICE_SESSION_IDLE_TTL` / `_MAX_TTL` | `30m` / `8h` | `session.Settings.BackOffice` |
| `IDENTITY_REAUTH_WINDOW` | `10m` | `session.NewReauthentication` |
| `IDENTITY_TOTP_KEY` | none, required | `totp.Cipher`; 32 bytes in base64 |
| `IDENTITY_WEBAUTHN_RP_ID` | `localhost` | `passkey.RelyingParty.ID` |
| `IDENTITY_WEBAUTHN_RP_NAME` | `AREA` | `passkey.RelyingParty.Name` |
| `IDENTITY_WEBAUTHN_ORIGINS` | `http://localhost:8080` | `passkey.RelyingParty.Origins` |
| `IDENTITY_EVENT_MAX_ATTEMPTS` / `_CONCURRENCY` | `15` / `2` | the event queue of the host |
| `IDENTITY_GOOGLE_*`, `IDENTITY_MICROSOFT_*`, `IDENTITY_PROVIDER_*` | see [sign-in providers](providers/sign-in.md) | `authkit.Config` |

The TOTP issuer is not a variable: `identity` passes `"AREA"`. `Origins` also takes the origin of an
Android app, `android:apk-key-hash:<SHA-256 of its certificate, base64url>`, next to at least one web origin;
an iOS app sends the `https` origin and needs no entry ([mobile passkeys](mobile/passkeys.md)).

**The library validates only the relying party and the providers.** A zero lifetime gives dead sessions, and
`HashConcurrency: 0` blocks every password operation until it fails with `password.ErrBusy`: validate your
settings, as `Config.Validate` of `identity` does.

Fixed in the code, not configurable:

| Limit | Value |
| --- | --- |
| Email / password / idempotency key | 254 / 12 to 128 / 255 characters |
| Login challenge | 5 minutes, 5 attempts |
| TOTP | SHA-1, 6 digits, 30 s step, one step before and after |
| Password reset | one link per account, single use; 32 e-mails prepared at once |
| Recovery codes | 10 per set |
| Passkey ceremony / name / answer | 5 minutes / 64 characters / 64 KiB |
| Staff enrollment | 10 minutes per stage, 5 codes tried, one e-mail a minute and 5 an hour |

### 3.3 Storage and migrations

`postgres.New(pool)` returns one `*postgres.Store` that implements every store interface of the library.
The goose migrations are `migrations.FS` (`authkit/storage/postgres/migrations`). Tables are not
schema-qualified: they go in the `search_path` of the role, the `identity` schema on the stack
(`deploy/compose/db-init.sh`).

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

- `identity` merges these files with its own queue tables (`server/internal/identity/store/migrations`) and
  runs `identity migrate`. Version numbers must stay unique across both sets.
- The audit and statistics migrations grant rights to the roles `identity_retention` and `grafana` **only if
  they exist**: create them before migrating, as `db-init` does.
- A new table or column is a new migration here, then `make -C authkit generate` for the sqlc code.

### 3.4 Construction order

Store, then accounts and sessions, then the factors, then what uses them. `Secrets`, `Mailer` and `Host`
below are yours: the sum of the interfaces of 3.1.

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

`Language` of `password.Settings` is left nil here: the account then keeps the default language of the
database. `identity` passes `lang.Normalize`.

Reset e-mails are sent in the background: at shutdown, once no more requests come in, call `accounts.Wait()`
**before** closing the pool.

The providers are built separately. `HTTPClient` is required even with no provider, and nothing is called at
start-up:

```go
library, err := authkit.New(authkit.Config{
	Providers:  []authkit.Provider{google.New(id, federation.NewSecret(secret))},
	HTTPClient: client,
})
// library.Federation.IDs()
```

### 3.5 Events and outbox delivery

An event is written **in the transaction of its change**, together with its job: a rolled back change emits
nothing. This needs both:

1. a store made with `WithOutbox` (without it, changes are silently not reported);
2. a `postgres.Queue` whose job calls `handler.Handle(ctx, eventID)` and **retries on error**.

`Handle` sends the e-mail and marks the event handled. Delivery is at least once, so an e-mail can be sent
twice. An event of a deleted account, or already handled, is ignored. Today the events emitted are
`factor_enabled`, `factor_disabled`, `passkey_added`, `passkey_removed` and `password_changed`. `factor_reset` and
`role_changed` are defined and handled, but nothing emits them. A new kind needs its constant, its case in
`Event.Validate`, a migration of the `ck_outbox_events_kind` constraint and its e-mail.

## 4. Tasks

The snippets use the values built above. They leave out what the host must add: input decoding, rate limits
and the mapping of errors ([section 5](#5-errors-to-map-to-http)).

### 4.1 Accounts and passwords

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

- A registration replaces an account that was never confirmed. If the e-mail cannot be sent, no account is
  left (`ErrEmailNotSent`).
- `Authenticate` gives the same `ErrWrongCredentials` for an unknown email and a wrong password, after the
  same hashing work. It does not limit attempts: the host does.
- `Authenticate` opens **no session**. Follow the flow below.

**Forgotten password** ([routes and limits](password-reset.md)):

```go
// Always answers the same, before looking for the account.
err := accounts.RequestPasswordReset(ctx, email, "fr")
// Later, with the token of the link.
user, err := accounts.ResetPassword(ctx, token, newPassword) // opens no session
```

- `RequestPasswordReset` returns only a `ValidationError` (a value that no account can have). Unknown,
  unconfirmed and staff accounts without TOTP get no e-mail; a sending that fails is logged, not returned.
- `ResetPassword` closes every session, login and enrollment challenge and pending ceremony of the account and
  keeps its second factors. It returns `ErrInvalidResetToken` for a token that is unknown, expired, replaced
  or used.
- Because a reset can run while someone signs in with the former password, call `accounts.Unchanged` after
  opening what the password gave (4.2).
- Neither call limits attempts: the host does.

### 4.2 Sign-in

```mermaid
flowchart TD
    A[accounts.Authenticate] -->|error| X[Refused]
    A --> B{"enrolments.Required:<br/>staff without confirmed TOTP?"}
    B -->|yes| C[enrolments.Start: e-mail code]
    C --> D[enrolments.Begin: TOTP secret]
    D --> E["enrolments.Confirm: recovery codes<br/>and session of two steps"]
    B -->|no| F{second.Challenge}
    F -->|nil: no factor| G[sessions.Open: one step]
    F -->|challenge| H["second.Complete: totp,<br/>passkey or recovery_code"]
    H -->|ErrRefused| H
    H -->|ErrChallengeExpired| A
    H --> I[Session of two steps]
```

The `answer…` functions are yours: they write the response.

**The order matters**: ask `enrolments.Required` first, or a staff member without TOTP who has a passkey
gets an ordinary challenge instead of the enrollment, and one with no factor gets a session that is refused at
its first use.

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

**Back-office sign-in**: the same flow with `backOffice` true. It is asked at the password step only, recorded
in the challenge, and the session that ends the sign-in takes it from there: `Complete` and
`enrolments.Confirm` give `done.BackOffice`. Only a staff account that passes the second step gets one. Answer
every other account as for a wrong password, including `password.ErrNotConfirmed`, as `identity` does
(`server/internal/identity/app/session.go`).

### 4.3 Sessions, lifetimes and re-authentication

```go
live, err := sessions.Validate(ctx, token) // session.ErrNoSession; also records the use
// live.User, live.Level, live.SecondFactor, live.BackOffice, live.Roles, live.ExpiresAt
err = sessions.Close(ctx, token) // closing again succeeds
```

- The token is opaque; the store keeps only its digest. There is no cache: a closed session stops at the
  next request.
- A session ends after `Idle` without use, and at the latest `Max` after its opening. `Opening.BackOffice`
  chooses the second pair of lifetimes and is kept with the session.
- `Level` is `session.OneStep` or `session.TwoSteps`.
- A session of an account with a platform role counts only if it has two steps and the account has a
  confirmed TOTP. A back-office session needs two steps (`Open` returns `ErrBackOfficeRefused` without them)
  and counts only while the account holds a role. Otherwise `Validate` returns `ErrNoSession`.

Before a sensitive action, ask for a recent proof. Opening the session is one.

```go
_, err := reauth.RequireRecent(ctx, token)
if errors.Is(err, session.ErrReauthenticationRequired) {
	// ask for the password, then:
	_, err = reauth.Reauthenticate(ctx, token, accounts.Proof(pw))
}
```

A passkey proves it too:

```go
ceremony, err := passkeys.BeginReauthentication(ctx, userID, token)
// browser: navigator.credentials.get with ceremony.Options; answer = its JSON
_, err = reauth.Reauthenticate(ctx, token, passkeys.Reauthentication(token, answer))
```

`session.Proof` is one method, `Verify(ctx, user)`. The password and the passkey implement it; a TOTP code
does not. To do a write and open a session in one transaction, use `sessions.In(tx)` with a
`storage.SessionCreator`.

### 4.4 Roles, permissions, and guarding an admin route

The roles and the matrix are in [platform roles](platform-roles.md). Three checks, all pure functions:

| Call | Question |
| --- | --- |
| `access.Can(who, permission)` | Do these roles allow this? |
| `access.CheckAccountAction(actor, target, permission)` | May this actor use it on **that account**? |
| `access.CheckRoleChange(actor, target, role)` | May this actor give or remove this role? |

**No route checks a role today** (#423). The library and `identity` have what the guard needs; this is the
recipe.

1. **Sign-in route of the back-office** (`gateway`): call `Login` with `back_office: true`, set by the route,
   never by a value of the client.
2. **Cookie**: `CompleteSecondStep` and `ConfirmStaffEnrolment` answer `back_office`. Put such a token in a
   cookie of the back-office only, and check the flag on **every** route that opens a session, the existing
   ones included, so that a back-office token never becomes the cookie of the product, nor the reverse.
3. **Guard**: call `ValidateSession`, then require the flag, the assurance level and the permission:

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

4. **Product routes** must refuse a session that answers `back_office`: today `gateway` ignores the flag
   there.
5. **Action on an account**: `gateway` cannot read the roles of the target, so `identity` does it in a new
   call that receives the session token:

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

6. **Errors**: map `access.ErrForbidden` to `403` and record the refusal in the audit log
   (`Outcome: audit.Denied`).

Changing roles is the same, with `CheckRoleChange`: the store decides nothing, so check first.

```go
err := access.CheckRoleChange(actor, principal.Principal{UserID: target, Roles: held}, principal.Support)
if err != nil {
	return err
}
dropped, err := store.GrantRole(ctx, storage.StaffRole{
	UserID: target, Role: principal.Support, GrantedBy: actor.UserID, GrantedAt: now,
})
```

- `GrantRole` and `TransferOwner` return `storage.Dropped`. A new role ends the sessions of the account; a
  **first** role also removes its TOTP, recovery codes, passkeys and pending challenges. Tell the person who
  grants it.
- `RemoveRole` ends no session, but `Validate` reads the roles at each call: a back-office session stops
  counting with the last role.
- The owner is set from the command line only ([platform roles](platform-roles.md#command-line)).

### 4.5 Second factor

Routes, limits and rules: [second factor](second-factor.md). **Ask for a recent re-authentication
(`reauth.RequireRecent`) before every change below**: the library does not do it.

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

`registered.RecoveryCodes` is filled only when the passkey is the first factor of the account.

The second step of a challenge, with a code or a passkey:

```go
done, err := second.Complete(ctx, challenge, session.TOTP, secondfactor.Proof{Code: code})
// or session.RecoveryCode, with the same field
// done.Token, done.ExpiresAt, done.User, done.SecondFactor

user, err := second.Pending(ctx, challenge) // not counted as an attempt
ceremony, err := passkeys.BeginSecondStep(ctx, user.ID, challenge)
// browser: navigator.credentials.get
done, err = second.Complete(ctx, challenge, session.Passkey, secondfactor.Proof{Assertion: answer})
```

- Every `Complete` on a live challenge counts as an attempt, accepted or not.
- Whether an account needs a second step is `second.Required`, never `passkeys.List` or
  `authenticator.Status` alone.
- A staff recovery code is not a second step: it only reopens an enrollment (`authenticator.Reopen`). No
  route calls `Reopen` yet.
- `authenticator.Confirm` and `Verify`, and the passkey calls, do not limit attempts: the host does.

**Adding a method.** Implement `secondfactor.Method` and give it to `secondfactor.New`, in the order in
which the clients should be offered it:

| Method | Contract |
| --- | --- |
| `Name()` | The name sent to clients and recorded in the session |
| `Enrolled(ctx, userID)` | Whether the account can use it now |
| `Pass(ctx, userID, proof, open)` | Check the proof, then call `open` once. Return `secondfactor.ErrRefused` for a refusal. Pass your transaction to `open` if the proof must be consumed with the session, else `nil` |

The challenge does not change, but also: add a field to `secondfactor.Proof` if `Code` and `Assertion` do
not fit; migrate the constraint `ck_sessions_second_factor_method`, which allows only `totp`, `passkey` and
`recovery_code`; extend `HasSecondFactor` if the method is a factor of its own; add its input to the API
contract.

### 4.6 Staff enrollment

Behaviour and limits: [second factor](second-factor.md), "First sign-in of a staff member". After
`enrolments.Start` (4.2):

```go
app, err := enrolments.Begin(ctx, challenge, emailCode) // the TOTP secret, once
done, err := enrolments.Confirm(ctx, challenge, appCode)
// done.Token (session of two steps, done.BackOffice) and done.RecoveryCodes, once
```

`Start` sends the e-mail during the call (no outbox). A `HeldError` says in `RetryAfter` how long to wait.
The limit of 5 attempts covers the e-mail code only: bound the application codes tried at `Confirm` in the
host.

### 4.7 External sign-in providers

**The flows are not built**: authorisation request, code exchange, ID token verification and account linking
(#527 to #530). What exists is `federation.Provider`, `Registry` (`IDs`, `Provider`, `Discover`) and the
issuer check of each provider. Configuration, rules and how to add one:
[sign-in providers](providers/sign-in.md).

### 4.8 Audit log

Fields, protection and limits: [audit log](audit-log.md). `audit` does not check who calls: ask for
`access.AuditRead` first.

```go
_, err := auditLog.Record(ctx, audit.Entry{
	Actor: actor.UserID, Subject: target, Operation: "admin.users.disable",
	Outcome: audit.Succeeded, RequestID: requestID,
})

page, err := auditLog.List(ctx, audit.Filter{Subject: target}, cursor, 0) // 0: 20 entries
// page.Entries, page.Next
err = auditLog.Export(ctx, actor.UserID, requestID, audit.Filter{Subject: target}, w) // CSV
```

To make an entry exist only if the change commits:

```go
err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
	// ... the change, in tx ...
	entry.OccurredAt = now
	_, err := postgres.AppendAuditTx(ctx, tx, entry)
	return err
})
```

Set `NoActor: true` when no account acted. `Operation` and `Target` accept no space and no `@`.

## 5. Errors to map to HTTP

Test with `errors.Is` (errors are wrapped), and with `errors.AsType` for `password.ValidationError` and
`enrolment.HeldError`. The statuses and codes below are those of `identity`
(`server/internal/identity/app/errors.go`, `passkeys.go`, `passkeysignin.go`). Any other error is a `500`.

| Library error | HTTP | API code |
| --- | --- | --- |
| `password.ValidationError` | 422 | one code per invalid field |
| `password.ErrKeyTooLong` | 422 | `request.validation_failed` |
| `password.ErrKeyReused`, `ErrInProgress` | 409 | `idempotency.key_reused`, `idempotency.in_progress` |
| `password.ErrInvalidToken` | 422 | `auth.invalid_confirmation_token` |
| `password.ErrWrongCredentials`; `session.ErrBackOfficeRefused` at sign-in | 401 | `auth.invalid_credentials` |
| `password.ErrInvalidResetToken` | 422 | `auth.invalid_reset_token` |
| `password.ErrNotConfirmed` | 403 | `auth.email_not_confirmed` |
| `password.ErrBusy`, `ErrEmailNotSent`; `enrolment.ErrCodeNotSent` | 503 | `server.unavailable` |
| `session.ErrNoSession` | 401 | `auth.unauthenticated` |
| `session.ErrReauthenticationRequired` | 403 | `auth.reauthentication_required` |
| `secondfactor.ErrChallengeExpired`; `enrolment.ErrExpired` | 401 | `auth.challenge_expired` |
| `secondfactor.ErrRefused`, `totp.ErrInvalidCode`; `enrolment.ErrWrongCode` | 401 | `auth.invalid_second_step` |
| `totp.ErrAlreadyEnabled` | 409 | `auth.factor_already_enabled` |
| `totp.ErrNotEnrolled`; `enrolment.ErrNotStarted` | 409 | `auth.enrolment_not_started` |
| `totp.ErrNotEnabled`, `recovery.ErrNotEnabled` | 409 | `auth.factor_not_enabled` |
| `totp.ErrStaffFactor`, `passkey.ErrStaffNeedsTOTP` | 403 | `auth.factor_required` |
| `enrolment.HeldError` | 429 + `Retry-After` | `auth.rate_limited` |
| `passkey.ErrNoCeremony` (registration) | 409 | `auth.enrolment_not_started` |
| `passkey.ErrRejected` (registration) | 422 | `auth.passkey_rejected` |
| `passkey.ErrRejected` and `ErrCloned` (sign-in, re-authentication) | 401 | `auth.invalid_second_step` |
| `passkey.ErrNoPasskey` | 401 at sign-in, 409 at re-authentication | `auth.invalid_second_step`, `auth.factor_not_enabled` |
| `passkey.ErrAlreadyRegistered` | 409 | `auth.passkey_already_registered` |
| `passkey.ErrNotFound` | 404 | `auth.passkey_not_found` |
| `passkey.ErrName` | 422 | invalid field `/name` |

Not mapped, because no route reaches them: `access.ErrForbidden` (make it a 403), `audit.ErrInvalid` (a
422), `totp.ErrNotStaff`, `recovery.ErrStaff`, `storage.ErrOwnerExists` and the `federation` errors.

## 6. Testing

```sh
make -C authkit test    # real PostgreSQL through testcontainers: Docker is needed
make -C authkit check   # generated code, lint, tests, vulnerabilities
```

To test a host:

- **Database**: a real PostgreSQL 18 migrated with `migrations.FS`. The helper `authkit/internal/pgtest` is
  internal; the server has its own, `server/internal/platform/pgtest`.
- **Clock**: any `Now()`; `clock.Fake` of the server moves only when told, which tests expiry.
- **Secrets**: the real ones in the server. Inside `authkit`, tests use small stand-ins (see
  `secondfactor/passkey/passkey_test.go`).
- **Providers**: `federationtest.New(t)` serves a fake provider; give its `HTTPClient()` to `authkit.Config`.
  No test calls a real one.
- **Passkeys**: the tests use a virtual authenticator written in test files
  (`secondfactor/passkey/authenticator_test.go`), which is not exported.

## 7. What is missing

- Back-office: no public sign-in route or cookie (#423, #424), no guard and no admin route (4.4). The internal
  token carries no roles, so only `gateway`, through `ValidateSession`, and `identity` know them.
- Accounts: no change of password or e-mail by a signed-in user, no disabling, deletion or export, although
  permissions such as `accounts.moderate` and `accounts.erase` exist.
- No reset of a second factor, although `accounts.reset_second_factor` and the `factor_reset` event exist. A
  staff member who lost their phone has no way back through the API.
- No client screen manages the authenticator application (#508, #512) or enrolls the staff (#313). Passkeys
  have screens on the web and in the app; the app ones have not been tried on a device and iOS is not built
  ([mobile passkeys](mobile/passkeys.md)). The link of a password reset opens the web page, not the app.
- Sign-in with a provider (#527 to #530) and passkey without password (#507).
- Audit log: nothing writes to it, nothing purges it (#425).
- No rotation of the TOTP key.
- The `team`, `admin`, `apikey`, `lifecycle` and `protect` packages named in ADR 0027 do not exist.
