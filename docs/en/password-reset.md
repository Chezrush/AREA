# Forgotten password

A link by e-mail replaces a forgotten password (#516): the library (`authkit/password`), the calls of
`identity` and two public routes.

## Flow

1. `POST /api/v1/auth/password-resets` with `email` always answers `202` with an empty body. `identity`
   looks for the account **after** answering, so neither the answer nor its time says whether there is one.
2. A confirmed account gets an e-mail, in English or French from `Accept-Language`, with a link to
   `IDENTITY_PASSWORD_RESET_URL#token=…`. In the fragment, the token never reaches an HTTP server or its log.
3. `POST /api/v1/auth/password-resets/confirm` with `token` and `password` (12 to 128 characters) answers
   `204`. It opens no session: sign in with the new password.
4. A second e-mail says that the password was changed.

| Answer of the confirmation | Meaning |
| --- | --- |
| `422 auth.invalid_reset_token` | The token is unknown, expired, replaced by a newer request or already used |
| `422 request.validation_failed` on `/password` | The new password is too short or too long; the link stays usable |
| `429 auth.rate_limited` | Too many uses of links from this address |

## In the clients

| Client | Pages |
| --- | --- |
| Web | The "Forgot your password?" link of the login, `/forgot-password`, `/reset-password` (where the link of the e-mail opens), and past the login limit a countdown with the way to a new password |
| Mobile | The same link and screens. The link of the e-mail opens the web page: in the app, paste the link in the new password screen (no App Link is set up yet) |

## What a reset does, and does not

- In one transaction: the new password (argon2id), and every session, login challenge, pending passkey
  ceremony and unconfirmed TOTP enrolment of the account is removed.
- **The second factor stays.** The authenticator application, the passkeys, the recovery codes and the
  platform roles are untouched: the next sign-in asks for the second step. Reading a mailbox is not enough
  to get into a protected account.
- **A staff account without a confirmed TOTP gets no link**, even with a passkey: its next sign-in would
  send the enrollment code to the same mailbox, so reading it would be enough to take the account. The
  request still answers `202`, and a link issued before the account got its role is refused. To unblock
  such a person, an administrator revokes the role, the person resets their password, then the
  administrator grants the role again and the enrollment happens at the next sign-in.
- A reset also removes the enrollment challenges of the account.
- A sign-in that checked the former password while the reset ran does not survive it.
- An account that was never confirmed gets no link: register the address again.
- The failed logins counted for the e-mail address, from everywhere together and from the address that
  confirms, are cleared. So a user whom the login limit blocks recovers at once. Those counted per other
  IP address and e-mail, and per IP address, end with their window. The limits on login challenges and
  second steps are **not** cleared.

## Tokens and limits

- 32 random bytes; the table `identity.password_resets` keeps the SHA-256 digest only, one row per account.
  A new request replaces the previous link. A link works once, for `IDENTITY_PASSWORD_RESET_TTL` (1 hour).

| Limit | Default | Settings |
| --- | --- | --- |
| Requests per e-mail address | 5 per hour | `GATEWAY_PASSWORD_RESET_ACCOUNT_LIMIT`, `_WINDOW` |
| Requests per IP address | 10 per hour | `GATEWAY_PASSWORD_RESET_IP_LIMIT`, `_WINDOW` |
| Uses of a link per IP address | 10 per 15 minutes | `GATEWAY_PASSWORD_RESET_CONFIRM_IP_LIMIT`, `_WINDOW` |

Past a limit the answer is `429` with `Retry-After`. Requests are counted apart from the logins. No log
line holds the token, a password or the e-mail address.

## Known limits

- The e-mail is sent in the background of `identity`, not through its queue, which would have to keep the
  token. It is lost if the service stops abruptly or the SMTP server refuses it: the user asks again. At
  most 32 are prepared at once; beyond that a request is dropped and logged as `password_reset.dropped`.
- Someone can use up the requests of an address, or cancel a pending link by asking for another one.
- Without Redis the limits do not apply.

## Try it

`make dev`, register and confirm an account, then ask for a link at <http://localhost:8080/forgot-password>
and open the message in Mailpit (<http://localhost:8025>).
