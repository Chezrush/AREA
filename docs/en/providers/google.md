# Google

Code: `server/internal/connector/providers/google/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `new_email` | action, polled (60 s, 30 s at least) | none | `message_id`, `from`, `subject`, `received_at` |
| `create_event` | reaction | `title`, `start` (`2026-12-31T09:00:00+01:00`), `duration_minutes` (30 if empty), `description` | `event_id`, `url` |

The event is created in the primary calendar of the connected user. `start` accepts a reference such
as `{{ trigger.received_at }}`.

## Detection of new emails

`connector` reads the history of the mailbox (`users.history.list`), limited to the messages added to
the inbox, then the `From` and `Subject` headers of each one. The body of an email is never read. The
cursor is a history id. The first poll only notes it: the emails already there are not replayed. The
external id of an event is the id of the message.

**Limits:**

- A poll reads about twenty emails; the next ones follow at the next polls.
- Gmail keeps the history for a limited time, about a week or more. A poll that asks for a history
  that is gone starts again from now: the emails received in between are not reported.
- An email deleted before the poll reads it gives no event.
- An encoded header in another charset than UTF-8, ISO-8859-1 or US-ASCII is published as it was
  received (`=?…?=`).

## Idempotency

The id of the event is a SHA-256 of the idempotency key of the step. Google refuses a second event
with the same id (`409`): `connector` then reads the first one and returns its link, so a retry does
not create a duplicate. If that event was deleted in the meantime, its id stays taken: the step fails
(`provider.rejected`) and no event is created. Google documents that it does not guarantee to detect every collision at
creation time.

## Access

OAuth 2.0 authorization code flow with PKCE and a client secret. `access_type=offline` asks for a
refresh token, and `prompt=consent` asks for it again at each new authorization.

| Scope | Why |
| --- | --- |
| `https://www.googleapis.com/auth/gmail.metadata` | list the new emails, read their headers and the address of the account; no access to their content |
| `https://www.googleapis.com/auth/calendar.events.owned` | create events in the calendars that the user owns |

The user must grant both on the consent screen. Without Gmail the connection fails; without Calendar
it succeeds, and `create_event` is refused until the service is connected again.

## Disconnection

The access is withdrawn with `POST https://oauth2.googleapis.com/revoke`
([revoking a token](https://developers.google.com/identity/protocols/oauth2/web-server#tokenrevoke)), with
the refresh token when there is one.

**Limit:** Google withdraws every permission that the account gave to the Google Cloud project. Another
account of the product connected to the same Google account must then authorize it again.

## Lists of choices

`google.mail_labels` lists the labels of the mailbox (`GET /gmail/v1/users/me/labels`, allowed with
`gmail.metadata`), those of Gmail included. The value is the id of the label. No component has a label
parameter yet.

**Not offered: the calendars.** `calendarList.list` accepts none of the scopes above. It needs
`calendar.calendarlist.readonly` at least, and every connected user would have to connect again.
`create_event` writes to the primary calendar.

## Failures

| Google answers | Outcome |
| --- | --- |
| 401 | the token is refreshed and the request sent once more; refused again, the connection must be authorized again |
| `invalid_grant` at a refresh (expired or revoked token) | the connection must be authorized again |
| 429, or 403 with a quota or rate limit reason (`quotaExceeded`, `rateLimitExceeded`, `userRateLimitExceeded`, `dailyLimitExceeded`, `RATE_LIMIT_EXCEEDED`, `RESOURCE_EXHAUSTED`) | retried after `Retry-After`, or 30 s |
| 5xx, network error | `provider.unavailable`, retried |
| any other status, or 403 for another reason (`insufficientPermissions`, API not enabled) | `provider.rejected`, not retried |

## Setting up the application

This is done once by hand in the [Google Cloud Console](https://console.cloud.google.com); nothing in
the repository does it.

1. Create a project and enable the **Gmail API** and the **Google Calendar API**.
2. Configure the OAuth consent screen (external users) and declare the two scopes above.
3. Create an OAuth client of type *Web application*, with the value of
   `CONNECTOR_OAUTH_REDIRECT_URL` as authorized redirect URI.
4. Copy the client id and the client secret to `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` in
   `server/cmd/connector/.env`.
5. Add the Google account of each tester under *Test users*.

**While the application is not verified** by Google:

- only the declared test users can connect (100 at most);
- in the *Testing* publishing status, a refresh token expires after **7 days**: the service must then
  be connected again;
- `gmail.metadata` is a restricted scope: opening the application to everyone needs the verification
  of Google, with a security assessment.
