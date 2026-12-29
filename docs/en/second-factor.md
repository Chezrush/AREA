# Second factor: authenticator application, passkeys and recovery codes

The second factor of an account ([ADR 0027](adr/0027-identity-library.md)): the library
(`authkit/secondfactor`), the calls of `identity` and the public routes.

**What exists today**: a signed-in user can enroll an authenticator application, get recovery codes,
replace them and remove the application, and register passkeys through the API. Once a factor is enabled,
signing in asks for a second step: a code of the application, a passkey or a recovery code. A passkey also
re-authenticates. The web client and the mobile app offer the three
methods, the app only where a passkey can work ([passkeys](mobile/passkeys.md)). Passkeys are managed at
`/settings/security` on the web and in **Settings > Security** in the app; no screen manages the authenticator
application yet (#508, #512). A staff account without TOTP has to enroll it at sign-in (below), through the API
only. Signing in with a passkey and no password (#507) comes later (ADR 0027). The
back-office has no sign-in route yet (#423), so it has no passkey route either.

## Signing in

1. `POST /api/v1/auth/login` with the right password answers `202` with `challenge`, `methods`
   (`totp`, `passkey`, `recovery_code`) and `expiresAt`. No session, cookie or token exists yet. An account
   without a confirmed factor still gets `200`.
2. With a passkey, `POST /api/v1/auth/login/passkey-options` with `challenge` answers `publicKey`, the
   options of `navigator.credentials.get`, limited to the passkeys of the account.
3. `POST /api/v1/auth/login/second-step` with `challenge`, `method`, `session` (`cookie` or `bearer`) and
   the proof answers `200` with the session, as the login does. The proof is `code` for `totp` and
   `recovery_code`, and `credential` (the answer of the browser) for `passkey`.

| Answer of the second step or of its options | Meaning |
| --- | --- |
| `401 auth.invalid_second_step` | Wrong or already used code, a passkey answer that is not accepted, or a method that the account does not have |
| `401 auth.challenge_expired` | The challenge is unknown, older than 5 minutes, already used or has had 5 attempts: give the password again |
| `429 auth.rate_limited` | Options only: too many requests for this challenge or from this address |

- Asking for the options is not an attempt on the challenge. The refused requests are bounded by the values of
  the login limits (`GATEWAY_LOGIN_*`), in counters of their own; an answered one is not counted.
- Only the SHA-256 digest of a challenge is stored (`login_challenges`). An attempt is counted before the
  code is checked, and the session is written only if the challenge is still there: requests sent at once
  cannot pass the limit or open two sessions.
- The session has assurance level 2 and records when and how the step was passed.
  `GET /api/v1/auth/me` answers `secondStep.enabled` and, for such a session, `secondStep.passedAt`. A
  session opened before TOTP was enabled stays at level 1.
- **A challenge takes 5 attempts, and the gateway bounds how many challenges and failures there are**
  (table below). Expired challenges of an account are deleted at its next one.
- Each attempt is logged (`authentication attempt`, `operation: second_step`), never the code. A right password
  that opens a challenge has the outcome `second_step_required`, and `identity` logs
  `second_step.challenged` and `second_step.refused` with the user id, never the code or the challenge.

## First sign-in of a staff member

An account with a platform role and no confirmed TOTP gets **no session**, whatever other factor it has
(a passkey, recovery codes) ([ADR 0027](adr/0027-identity-library.md)):

| Step | Call | Answer |
| --- | --- | --- |
| Password | `POST /api/v1/auth/login` | `202` with `challenge`, `enrolmentRequired: true`, `methods: []`; a 6-digit code goes to the e-mail address, in the language of the account |
| E-mail code | `POST /api/v1/auth/login/enrolment/totp` with `challenge` and `code` | `200` with the TOTP `secret` and `uri`, this once |
| TOTP | `POST /api/v1/auth/login/enrolment/totp/confirm` with `challenge`, `code` and `session` | `200` with the session (assurance level 2) and ten `recoveryCodes`, this once |

- The e-mail code works once, lasts 10 minutes and takes 5 attempts. Accepted, it gives the enrollment
  10 minutes more. One challenge per account: signing in again replaces it and sends a new code, **without
  giving new attempts**.
- **Limits of the account**, answered `429 auth.rate_limited` with `Retry-After`: one e-mail a minute and 5 an
  hour; 5 codes tried in 10 minutes; and no new code while a challenge whose code was accepted is still live,
  so that someone who only knows the password cannot interrupt an enrollment. A sending that failed counts.
- **What these limits leave**: they are those of the account, so someone who has the password can use up the
  e-mails and the attempts, again after each window, and delay the real first sign-in. The e-mail codes that
  nobody asked for are the sign of it.
- Only digests are stored (`enrolment_challenges`); that of the code also needs the challenge token, which
  is not stored, so a copy of the database does not give the code. The code is not written to the outbox or
  the work queue: the e-mail is sent during the call, and `503 server.unavailable` means that it was not.
- `401 auth.invalid_second_step` is a wrong code; `401 auth.challenge_expired` an unknown, expired, used,
  replaced or worn out challenge; `409 auth.enrolment_not_started` a confirmation before the e-mail code.
- **With the password only, no TOTP can be enrolled**: the enrollment needs the e-mail code, and
  `POST /api/v1/auth/factors/totp` needs a session.
- **Every session of a staff account is checked**: it counts only if it passed a second step and the account
  has a confirmed TOTP. Giving a role, reopening an enrollment with a recovery code and confirming the
  enrollment also **delete** the sessions of the account, so a former token stays dead afterwards.
- **A factor registered before the first role is not trusted**: it may have been registered with the password
  alone. The role removes the authenticator application, the recovery codes and the passkeys
  ([platform roles](platform-roles.md)), and the enrollment above runs at the next sign-in. A passkey
  registration still under way when the role is given stores nothing. No `/v1/admin` route exists yet (#423): whatever
  route asks for a session, present or future, is closed to such an account.
- A passkey is an addition, offered after the TOTP, never in its place. Once signed in, a staff member
  registers one like anyone else (`/settings/security` on the web, **Settings > Security** in the app). Without
  the passkey at hand, the TOTP signs in.
- **No client sets the enrollment up yet** (back-office screens: #313): web and mobile say that the account
  has no authenticator application. A staff member enrolls with the three calls above.
- A staff recovery code only reopens an enrollment (`totp.Reopen`); the password alone then leads to the
  e-mail code again. **No route calls `Reopen` yet**: a staff member who lost their phone has no way back
  through the API.

To try it: give a confirmed account a role
(`docker compose exec identity /service staff grant you@example.org support`), then:

```sh
curl -i http://localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"you@example.org","password":"<password>","session":"bearer"}'
# the code is in Mailpit
curl -i http://localhost:8080/api/v1/auth/login/enrolment/totp -H 'Content-Type: application/json' \
  -d '{"challenge":"<challenge>","code":"<e-mail code>"}'
curl -i http://localhost:8080/api/v1/auth/login/enrolment/totp/confirm -H 'Content-Type: application/json' \
  -d '{"challenge":"<challenge>","code":"<application code>","session":"bearer"}'
```

## Back-office sign-in

The library and `identity` can open a back-office session, which has its own shorter lifetimes (30 minutes
without use, 8 hours at most). **No public route or cookie asks for one yet**: the back-office routes are #423
and #424.

- The host asks at the **password step**: `LoginRequest.back_office` of `identity`, set by the gateway from the
  route it was called on. The login or enrollment challenge records it (`back_office` column), and the session
  that ends the sign-in takes it from there. The second request cannot change it.
- Only a **staff account that passes the second step** gets one. Every other account is answered
  `auth.invalid_credentials`, as for a wrong password, even with the right password and even if it is
  unconfirmed or has a second factor: no challenge is made. A staff member without TOTP enrolls first, as
  above, and the enrollment ends in a back-office session.
- The rule is also held below the sign-in: `session.Open` and the session queries refuse a back-office session of one
  step or of an account without a role, and such a session stops counting when the last role is removed. A role
  removed between the password and the second step answers `auth.challenge_expired`, and an enrollment
  refused this way enables no TOTP.
- `CompleteSecondStep` and `ConfirmStaffEnrolment` answer `back_office`, so that the gateway never sets a
  back-office token as the cookie of the product, nor the reverse. `ValidateSession` answers `back_office`,
  `assurance_level` and `platform_roles` (the roles held now), which the guard of #423 needs.

## The second step, and what decides it

An account gets a challenge as soon as it has a factor, TOTP or a passkey on any host: never a session from
the password alone. `methods` offers `passkey` for the passkeys of this host; a member of the staff needs
TOTP too. An account whose passkeys all belong to another host passes with a recovery code; with none left,
`methods` is empty.

A method is one value of `secondfactor.Method` given to `secondfactor.New`: the challenge and the route keep
their shape; a method may need a new optional field in the request.

## Re-authentication with a passkey

`POST /api/v1/auth/reauthenticate/passkey-options` answers the options, bound to the session, then
`POST /api/v1/auth/reauthenticate` with `{"method":"passkey","credential":…}` proves who the user is.
The authenticator has to verify the user
(PIN or biometry). Without `method`, the route takes `password` as before. A refused answer is `401 auth.invalid_second_step`
and counts as a failed login, as a wrong password does. The options answer `409 auth.factor_not_enabled`
without a passkey on this host, and `403 auth.factor_required` to a member of the staff without TOTP.

## Attempt limits

The gateway counts in Redis, with the mechanism of the login limiter. Past a limit the answer is
`429 auth.rate_limited` with `Retry-After`, the same for every account.

| What is counted | Key | Default | Setting (`GATEWAY_…`) |
| --- | --- | --- | --- |
| Failed second steps (wrong code, challenge over) | IP address | 20 in 15 min | `SECOND_STEP_IP_LIMIT`, `SECOND_STEP_WINDOW` |
| Failed steps of a staff enrollment | IP address, own counter | 20 in 15 min | `SECOND_STEP_IP_LIMIT`, `SECOND_STEP_WINDOW` |
| Login challenges not passed | email and IP address | 5 in 15 min | `SECOND_STEP_ACCOUNT_LIMIT`, `SECOND_STEP_WINDOW` |
| Login challenges not passed | email, all IP addresses | 10 in 1 h | `SECOND_STEP_EMAIL_LIMIT`, `SECOND_STEP_EMAIL_WINDOW` |
| Wrong codes at the TOTP confirmation | user | 5 in 15 min | `TOTP_CONFIRM_ACCOUNT_LIMIT`, `TOTP_CONFIRM_WINDOW` |
| Wrong codes at the TOTP confirmation | IP address | 20 in 15 min | `TOTP_CONFIRM_IP_LIMIT`, `TOTP_CONFIRM_WINDOW` |
| Wrong passwords at re-authentication | those of the failed logins | | `LOGIN_…` |

- **Why challenges**: the second step carries a challenge and no account, and the gateway does not ask
  `identity` whose it is before trying it. It knows the email address when it gives the challenge out,
  after a right password, so it counts there: past the limit, the login
  answers `429` and does not give the
  challenge. `identity` has made it and logged `second_step.challenged` by then, so the refused login also
  counts as a failed one: after 5 from an address (50 per email in an hour) the login is refused before
  `identity` is asked. A code is not a proof of re-authentication yet; its refusals will count like a wrong
  password. A passed second step gives its
  challenge back. The internal API only adds the
  user to the answer of a login with a challenge, for the logs, and nobody learns anything
  about an account without its password.
- **Staff enrollment**: its challenges are not counted here. `identity` bounds the e-mails and the codes of
  the account (see the first sign-in above).
- **What remains**: with the password and many IP addresses, 10 challenges an hour are 50 codes an hour
  (up to twice that across the end of a window). About 3 codes in a million are accepted at one time, so
  a patient attacker has about 0.4 % of success a day. Watch the indicators of the
  [evidence file](security/sec-auth.md).
- **Never locked for good**: a window starts with its first count and a refusal does not extend it. But
  somebody who has the password can fill the limit again after each window and keep the owner out of the
  second step meanwhile. Sessions already open keep working. Resetting the
  [password](password-reset.md) stops them.
- **Without Redis the attempts pass** and `rate limit not enforced` is logged, as for the login. A
  challenge still takes only 5 attempts, counted by the database.

## Routes

All ask for a session. "Recent" means that the user proved who they are on this session less than
10 minutes ago, at the sign-in or with `POST /api/v1/auth/reauthenticate`
(`403 auth.reauthentication_required` otherwise).

| Route | Effect | Recent | Errors of its own |
| --- | --- | --- | --- |
| `GET /api/v1/auth/factors` | TOTP enabled and since when, recovery codes left, passkeys (name, creation, last use, synced). No secret, no key | no | |
| `POST /api/v1/auth/factors/totp` | A new secret and its `otpauth://` URI, this once | yes | `409 auth.factor_already_enabled` |
| `POST /api/v1/auth/factors/totp/confirm` | `{"code":"123456"}` enables TOTP and returns ten recovery codes, this once | yes | `429 auth.rate_limited`, `401 auth.invalid_second_step`, `409 auth.enrolment_not_started`, `409 auth.factor_already_enabled` |
| `DELETE /api/v1/auth/factors/totp` | Removes the secret, and the codes when no passkey is left | yes | `409 auth.factor_not_enabled`, `403 auth.factor_required` (staff) |
| `POST /api/v1/auth/factors/recovery-codes` | Ten new codes; the old ones stop working | yes | `409 auth.factor_not_enabled` |
| `POST /api/v1/auth/factors/passkeys/options` | `publicKey` for `navigator.credentials.create`, good for 5 minutes | yes | `403 auth.factor_required` (staff without TOTP) |
| `POST /api/v1/auth/factors/passkeys` | `{"name", "credential"}` stores the passkey (`201`), with ten recovery codes when it is the first second factor | yes | `422 auth.passkey_rejected`, `409 auth.enrolment_not_started` (ceremony used, expired or of another session), `409 auth.passkey_already_registered`, `403 auth.factor_required` |
| `PATCH /api/v1/auth/factors/passkeys/{passkeyId}` | `{"name"}` renames it | no | `404 auth.passkey_not_found` |
| `DELETE /api/v1/auth/factors/passkeys/{passkeyId}` | Removes it, and the codes when no factor is left | yes | `404 auth.passkey_not_found`, `403 auth.factor_required` (staff without TOTP) |

- None takes an `Idempotency-Key`: a replay must not return a stored secret or stored codes. If the answer
  of the confirmation is lost, ask for new codes.
- Enabling and removing TOTP send an e-mail in the language of the account, through the
  [outbox](architecture/README.md): the event is written in the transaction of the change. The one of a
  removal says whether a passkey remains, and with it the second step and the recovery codes.
- Adding and removing a passkey send an e-mail the same way; the one of a removal says whether another
  factor remains.
- The log lines `totp.enabled`, `totp.disabled` and `recovery_codes.regenerated` name the user, never a
  secret or a code.
- Wrong codes at the confirmation are limited (above). A pending enrollment does not expire.

## Try it

With the stack running (`make dev`), and `$TOKEN` from a login with `"session":"bearer"` less than ten
minutes old:

```sh
curl -i -X POST http://localhost:8080/api/v1/auth/factors/totp -H "Authorization: Bearer $TOKEN"
# add `secret` to an authenticator application, then give its code
curl -i http://localhost:8080/api/v1/auth/factors/totp/confirm -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"code":"123456"}'
curl -i http://localhost:8080/api/v1/auth/factors -H "Authorization: Bearer $TOKEN"
```

The e-mail arrives in Mailpit, the development mail server of the stack.

### In the web client

Open `http://localhost:8080` (not `127.0.0.1`), sign in, then **Account > Security** (`/settings/security`).

1. Name a passkey and choose **Add a passkey**. With a first second factor, the ten recovery codes are shown,
   this once, until **I have saved them** is pressed.
2. Sign out and sign in: after the password, the second step offers **Use my passkey**.
3. Back on the page, the list gives the creation and last use of each passkey; rename or delete them there.

- A change that needs a recent proof of identity opens a dialog that takes the password, or a passkey of the
  account, then does the change. Ten minutes after signing in is enough to see it.
- A browser without `PublicKeyCredential.parseCreationOptionsFromJSON` and `parseRequestOptionsFromJSON` (WebAuthn
  Level 3) is not offered to add or use a passkey: the page and the second step say so, and the codes work.
  The list, renaming and deleting stay.
- A cancelled prompt, or an authenticator that already holds a passkey of the account, gives a message on the page.

`pnpm --filter web e2e` runs `web/e2e/passkeys.spec.ts` in Chromium with a virtual authenticator: it adds a
passkey, then answers the second step with it. The API is simulated there, so signatures are not checked; the
tests of `authkit` check them.

## What the library does

| Call | Effect |
| --- | --- |
| `totp.Start` | A new secret, pending, in place of a pending one. Returns the `otpauth://` URI and the base32 secret, this once |
| `totp.Confirm` | A code of the application enables TOTP and returns ten recovery codes, this once |
| `totp.Status` | Enabled, and since when |
| `totp.Verify` | Checks the code of a sign-in |
| `totp.Disable` | Removes the secret, and the recovery codes when no passkey is left. Refused for a member of the staff |
| `totp.Reopen` | For staff only: uses up a recovery code and starts a new enrollment; the old secret stops working at once |
| `recovery.Use` | A recovery code as the second step. Refused for a member of the staff, who only has `totp.Reopen` |
| `recovery.Regenerate` | A new set of ten codes for an account with TOTP or a passkey; the old one stops working |
| `recovery.Remaining` | How many codes are left |

## Rules

- **Codes of the application**: RFC 6238 with SHA-1, 6 digits and 30 s steps, computed by
  [`pquerna/otp`](https://github.com/pquerna/otp). One step before and after the current one is accepted,
  for a phone whose clock differs.
- **A time step is used once**: once a code is accepted, the same one and any older one are refused. The
  database compares the steps, so two requests with the same code cannot both pass.
- **Recovery codes**: 80 random bits, shown as `XXXX-XXXX-XXXX-XXXX` in base32. Case, spaces and dashes
  do not matter when typed. Only the SHA-256 digest is stored. Each works once.
- **A recovery code is used up only when the session opens**: `recovery.Use` gives the function that opens
  the session its own transaction (`session.Sessions.In`), so the session and the used code are committed
  together or not at all.
- **Staff**: TOTP is mandatory, so it cannot be removed. A recovery code only reopens its enrollment.

## Passkeys

A service is made for one host: `passkey.New(passkey.RelyingParty{ID, Name, Origins}, …)`.

| Call | Effect |
| --- | --- |
| `BeginRegistration` | The options of `navigator.credentials.create`; the passkeys of the account are excluded |
| `FinishRegistration` | Checks the answer and stores the passkey under a name. Returns ten recovery codes when it is the first second factor of the account |
| `HasSecondFactor` | TOTP enabled or a passkey on any host: **the rule that decides whether signing in takes a second step** |
| `List` | Name, creation, last use and whether it is synced; never the key |
| `Rename`, `Delete` | Only a passkey of the account, on this host |
| `BeginSecondStep`, `VerifySecondStep` | The assertion that answers a sign-in challenge |
| `BeginReauthentication`, `Reauthentication` | The assertion that proves the user of a session again (`session.Proof`) |

- **A ceremony is bound** to the account, its kind and the session token or sign-in challenge it began with,
  of which only the digest is stored. It lasts 5 minutes and is used once, **even when the answer is
  refused**. Beginning again replaces it.
- **One host, one set of passkeys**: the relying party ID is stored with each passkey, so the application,
  the back-office and staging never accept each other's.
- **User verification** (PIN or biometry) is preferred for users at the second step, **required for every
  re-authentication** and **required for staff**.
- **Signature counter**: an assertion whose counter did not go up is refused and logged as
  `passkey.possible_clone`, unless the authenticator has no counter (0 before and after). Synced passkeys
  usually have none, so a copy of them is not detected this way.
- **Staff** enable TOTP first: a passkey is an addition. Removing passkeys never removes their TOTP. A
  member of the staff whose enrollment is reopened can neither use nor remove a passkey until they confirm it.
- **A user may have a passkey only.** Their recovery codes are given with the first factor and removed with
  the last one, so that a lost key is not a lost account; enabling TOTP later gives a new set in place of the
  first. Whether an account has a second factor is `HasSecondFactor`, never `List` or `totp.Status` alone.
- **Attestation** is not asked for (`none`) and no metadata service is used: `identity` calls nothing.

### Configuration

| Variable | Development | On a host (`compose.prod.yaml`) |
| --- | --- | --- |
| `IDENTITY_WEBAUTHN_RP_ID` | `localhost` | `AREA_HOST` |
| `IDENTITY_WEBAUTHN_ORIGINS` (comma-separated) | `http://localhost:${HTTP_PORT}` | `https://AREA_HOST` |
| `IDENTITY_WEBAUTHN_RP_NAME` | `AREA` | `AREA` |

`identity` does not start when the ID is not a domain (an IP address is refused), or an origin is not
`https` (`http` for `localhost` only) on that domain. A browser uses a passkey only on its domain: open the
development stack on `localhost`, not `127.0.0.1`. **Changing the ID makes the registered passkeys
unusable.** On a host this includes changing `AREA_HOST`. The former passkeys stay in the database but no
longer show and cannot be used or removed through the application. Their accounts still count as having a
second factor: a user with no TOTP signs in with a recovery code and registers a new passkey, but the former
one stays until it is deleted in the database. Plan such a move before users register passkeys.

### Library

WebAuthn needs CBOR, COSE keys and attestation parsing, so it is not written by hand:
[`go-webauthn/webauthn`](https://github.com/go-webauthn/webauthn) v0.18.2 (BSD-3-Clause, maintained, still
0.x so a minor version may break the API). It brings `go-webauthn/x` (BSD), `fxamacker/cbor` (MIT, also used
by the tests), `golang-jwt/jwt` (MIT), `google/go-tpm` (Apache-2.0), `go-viper/mapstructure` (MIT),
`tinylib/msgp` and `philhofer/fwd` (MIT) and `x448/float16` (MIT). `govulncheck` on 2026-12-28: no
vulnerability reached by `authkit` or `server`.

The library checks the signatures with the Go standard library; `authkit` does no cryptography itself, and
gives it the challenges and user handles from the randomness of the server. It only receives bytes, never an
HTTP request.

## Secrets at rest

A TOTP secret is encrypted by `identity` with the platform envelope (AES-256-GCM, a data key per value)
before it is stored in `totp_credentials`, with the additional data `identity/totp/<user_id>`: a sealed
secret copied to another account does not open. The identifier of the key is stored next to it.

The key is `IDENTITY_TOTP_KEY`, 32 bytes in base64 (`openssl rand -base64 32`). `identity` does not start
without it, and refuses the public key of `.env.example` outside development. Keep it apart from the
database: without it, every enrolled user has to use a recovery code and enroll again. Changing the key has
no tooling yet.

## Check it

```sh
make -C authkit test
make -C server test
```

The tests of `authkit/secondfactor` run the calls above against a real PostgreSQL: wrong code, replayed
step, one code sent eight times at once, secret copied to another account or altered by one byte. Those of
`server/internal/identity/app` enroll, confirm and remove through `identity`, with the events, and the
conformance test of the gateway covers every route and error. Those of `identity` register a passkey, refuse a wrong origin and a used or expired ceremony, and check the events; `passkeysignin_test.go` signs in and re-authenticates with a virtual security key: wrong challenge, key of another account, counter going backwards, no recovery code left. Passkeys
are tested with a virtual authenticator: wrong origin, host or challenge, expired or replayed ceremony,
passkey of another account, counter going backwards, missing user verification for staff. The sign-in in two steps is tested there too (`secondstep_test.go`: no factor,
expiry, sixth attempt, reused code, concurrency).
