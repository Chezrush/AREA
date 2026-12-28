# Second factor: authenticator application and recovery codes

The library side of the second factor ([ADR 0027](adr/0027-identity-library.md)).

**What exists today**: `authkit/secondfactor/totp` and `authkit/secondfactor/recovery`, their two tables
and the encryption key of `identity`. **No route calls them yet**: nobody can enable a second factor, and
signing in asks for none. The routes, the e-mails, the re-authentication and the limit of attempts come
with #500, #501 and #502. Passkeys are #505.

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

## Try it

```sh
make -C authkit test
```

The tests of `authkit/secondfactor` run the calls above against a real PostgreSQL: wrong code, replayed
step, one code sent eight times at once, secret copied to another account or altered by one byte.
