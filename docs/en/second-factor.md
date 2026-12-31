# Second factor: authenticator application and recovery codes

The second factor of an account ([ADR 0027](adr/0027-identity-library.md)): the library
(`authkit/secondfactor`), the calls of `identity` and the public routes.

**What exists today**: a signed-in user can enroll an authenticator application, get recovery codes,
replace them and remove the application. **Signing in asks for no second factor yet** (#502), so nothing
uses a recovery code through the API either. No client screen exists (#508, #512). Staff enrollment at
sign-in is #673, passkeys #505.

## Routes

All ask for a session. "Recent" means that the user proved who they are on this session less than
10 minutes ago, at the sign-in or with `POST /api/v1/auth/reauthenticate`
(`403 auth.reauthentication_required` otherwise).

| Route | Effect | Recent | Errors of its own |
| --- | --- | --- | --- |
| `GET /api/v1/auth/factors` | TOTP enabled and since when, recovery codes left. No secret | no | |
| `POST /api/v1/auth/factors/totp` | A new secret and its `otpauth://` URI, this once | yes | `409 auth.factor_already_enabled` |
| `POST /api/v1/auth/factors/totp/confirm` | `{"code":"123456"}` enables TOTP and returns ten recovery codes, this once | yes | `401 auth.invalid_second_step`, `409 auth.enrolment_not_started`, `409 auth.factor_already_enabled` |
| `DELETE /api/v1/auth/factors/totp` | Removes the secret and the codes | yes | `409 auth.factor_not_enabled`, `403 auth.factor_required` (staff) |
| `POST /api/v1/auth/factors/recovery-codes` | Ten new codes; the old ones stop working | yes | `409 auth.factor_not_enabled` |

- None takes an `Idempotency-Key`: a replay must not return a stored secret or stored codes. If the answer
  of the confirmation is lost, ask for new codes.
- Enabling and removing TOTP send an e-mail in the language of the account, through the
  [outbox](architecture/README.md): the event is written in the transaction of the change.
- The log lines `totp.enabled`, `totp.disabled` and `recovery_codes.regenerated` name the user, never a
  secret or a code.
- **No limit of attempts yet** (#504). The confirmation asks for a recent re-authentication, so a stolen
  session alone cannot try codes on a pending enrollment; one opened less than 10 minutes ago still can,
  without bound. A pending enrollment does not expire.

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

## What the library does

| Call | Effect |
| --- | --- |
| `totp.Start` | A new secret, pending, in place of a pending one. Returns the `otpauth://` URI and the base32 secret, this once |
| `totp.Confirm` | A code of the application enables TOTP and returns ten recovery codes, this once |
| `totp.Status` | Enabled, and since when |
| `totp.Verify` | Checks the code of a sign-in |
| `totp.Disable` | Removes the secret and the recovery codes. Refused for a member of the staff |
| `totp.Reopen` | For staff only: uses up a recovery code and starts a new enrollment; the old secret stops working at once |
| `recovery.Use` | A recovery code as the second step. Refused for a member of the staff, who only has `totp.Reopen` |
| `recovery.Regenerate` | A new set of ten codes; the old one stops working |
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
conformance test of the gateway covers every route and error.
