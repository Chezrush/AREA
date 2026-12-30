# Google

Code: `server/internal/connector/providers/google/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `new_email` | action, polled (60 s, 30 s at least) | none | `message_id`, `from`, `subject`, `received_at` |
| `event_starting` | action, polled (60 s, 30 s at least) | `lead_minutes` (5 to 1,440, 15 if empty) | `event_id`, `title`, `start`, `end`, `location`, `url` |
| `new_file` | action, polled (60 s, 30 s at least) | `folder` (the end of the address of the folder, or `root` for My Drive) | `file_id`, `name`, `type` (MIME type), `url`, `created_at` |
| `create_event` | reaction | `title`, `start` (`2026-12-31T09:00:00+01:00`), `duration_minutes` (30 if empty), `description` | `event_id`, `url` |
| `send_email` | reaction | `to` (ten addresses at most, separated by commas), `subject`, `body` (plain text) | `message_id` |
| `append_row` | reaction | `spreadsheet` (the part of its address after `/d/`), `sheet` (name of the tab), `value_1` to `value_8`, `interpret_values` (off if empty) | `range` |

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

## Detection of events about to start

At each poll, `connector` reads the primary calendar (`events.list`) from now to `lead_minutes` later, each
occurrence of a recurring event on its own. An event is reported once, when it enters that period.

- Google compares and `connector` publishes instants, not local times: `start` and `end` are in UTC, whatever
  the zone of the calendar or of the event. A change of clocks shifts nothing.
- An event is identified by its id and its start. When it is moved, it is reported again before its new start.
- Left out: the events that last whole days, the cancelled ones, those that the user declined, the working
  locations, the absences and the birthdays.
- The first poll reports nothing. An event that is already within the lead time comes with the second one.

**Limits:**

- An event created or moved less than one interval before its start may be missed, and so is one that starts
  while Google or AREA is unavailable: an event that has started is no longer reported.
- A poll reads five pages of a hundred events, the soonest ones; the next ones come as time passes.
- Only the primary calendar is read.

## Detection of new files

At each poll, `connector` checks that the folder is there, then lists its files (`files.list`), the last
created first. The cursor holds the ids already seen, so a file moved to the folder is reported as a new one,
even when it is old. Only the description of the files is read, never their content.

- The first poll only notes the files. An event is identified by the folder and the file.
- A file that leaves the folder and comes back is not reported again, nor is a file that is renamed or edited.
- Sub-folders and what they hold are left out.
- A folder that is missing, in the trash or not visible to the user refuses the poll. A list that Google
  calls incomplete is not used: the poll is retried.

**Limits:**

- Beyond 500 files in the folder, only the 500 last created are watched: an older file moved there is not
  reported.
- A file that stays in the folder for less than one interval gives no event.
- The folders of shared drives are not supported.

## Idempotency

The id of the event is a SHA-256 of the idempotency key of the step. Google refuses a second event
with the same id (`409`): `connector` then reads the first one and returns its link, so a retry does
not create a duplicate. If that event was deleted in the meantime, its id stays taken: the step fails
(`provider.rejected`) and no event is created. Google documents that it does not guarantee to detect every collision at
creation time.

Gmail has no idempotency key for an email. A `send_email` whose answer was lost, or answered with a 5xx
although Gmail had sent it, sends **a second email** when the step is retried.
Google Sheets has none for a row either: `append_row` then adds **a second row**.

## Sending an email

The email leaves from the Gmail address of the connected user; Gmail adds the sender and the date.

- `to` takes plain addresses (`ada@example.com`), not `Ada <ada@example.com>`: the `from` of `new_email` cannot be
  used as it is. An address in another alphabet is refused.
- A line break or another control character in `subject` is refused when the workflow is saved, and again when
  the step runs, with the values of the references. The subject and the text are then encoded: neither can add a
  header or a recipient.
- An email that Gmail accepts can still fail to be delivered. Gmail says so in the mailbox of the user, and the
  step stays a success.

## Adding a row to a sheet

The row goes after the last table of the tab (`spreadsheets.values.append`), in a new row, from the first
column of that table. A value left out in the middle gives an empty cell. A row without any value is refused.

**Give the tab a header.** Google finds the table from the cells that are filled. In an empty tab, a first row
without `value_1` makes a table that starts in the second column, and the next rows start there too. A first
row with a title above every column used avoids it.

**Formulas.** The values often come from strangers: the subject of an email, the title of an issue. A cell that
starts with `=`, `+`, `-` or `@` could run a formula and send the content of the sheet elsewhere. So the values
are stored as text (`valueInputOption=RAW`), `=1+1` included; a number or a date is then text too. With
`interpret_values`, Google reads each value as if the user had typed it: it is meant for values that the user
controls.

**Limits:**

- The text of a cell can become a formula again when the sheet is exported to CSV and opened in another program.
- Only Google Sheets are supported, not an Excel file stored in Drive.

**Why this scope.** `drive.file` only opens the files that the user picks in a window of Google, which the clients
do not have. `spreadsheets` is the narrowest other scope that can write in a sheet of the user.

## Access

OAuth 2.0 authorization code flow with PKCE and a client secret. `access_type=offline` asks for a
refresh token, and `prompt=consent` asks for it again at each new authorization.

| Scope | Why |
| --- | --- |
| `https://www.googleapis.com/auth/gmail.metadata` | list the new emails, read their headers and the address of the account; no access to their content |
| `https://www.googleapis.com/auth/calendar.events.owned` | create events in the calendars that the user owns, read those about to start in the primary one |
| `https://www.googleapis.com/auth/drive.metadata.readonly` | list the files of a folder: names, types and dates, no access to their content |
| `https://www.googleapis.com/auth/gmail.send` | send emails; no access to the mailbox |
| `https://www.googleapis.com/auth/spreadsheets` | add a row to a sheet; the scope also allows to read and change every sheet of the user, which AREA does not do |

The user should grant them all on the consent screen. Without Gmail the connection fails; without another
one it succeeds, and the components that need it are refused until the service is connected again:
`create_event` and `event_starting` for Calendar, `new_file` for Drive, `send_email` for sending emails, `append_row` for Sheets.
`calendar.events.owned` is enough to read the events: no wider scope is asked for.

**Why a restricted scope for Drive.** `drive.file`, which is not restricted, only shows the files that the user
picks one by one or that AREA created: it cannot see a new file in a folder. `drive.metadata.readonly` is the
narrowest scope that can. Google classes it as restricted, like `gmail.metadata`, which already requires
the same verification.

**A service connected before a scope was added** keeps the scopes that the user had granted. What it already
did goes on. A component that needs the new scope gets a 403 (`insufficientPermissions` or
`ACCESS_TOKEN_SCOPE_INSUFFICIENT`), with a message that says to connect the service again:

- a reaction fails (`provider.rejected`, not retried), and the run shows the reason;
- the poll of an action is refused. `engine` logs it and tries again at the next interval, but **the user is
  not told**: the workflow stays active without any run.

The remedy is to connect the service again: Google then asks for every scope. To warn the user, compare the
`permissions` of the service in `/about.json` with those of the connection (`GET /v1/connections`).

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
| any other status, or 403 for another reason (`insufficientPermissions`, API not enabled) | `provider.rejected`, not retried; the message says whether to connect again, to enable the API, or that something is missing |

## Setting up the application

This is done once by hand in the [Google Cloud Console](https://console.cloud.google.com); nothing in
the repository does it.

1. Create a project and enable the **Gmail API**, the **Google Calendar API**, the **Google Drive API** and the
   **Google Sheets API**.
2. Configure the OAuth consent screen (external users) and declare the scopes above.
3. Create an OAuth client of type *Web application*, with the value of
   `CONNECTOR_OAUTH_REDIRECT_URL` as authorized redirect URI.
4. Copy the client id and the client secret to `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` in
   `server/cmd/connector/.env`.
5. Add the Google account of each tester under *Test users*.

**While the application is not verified** by Google:

- only the declared test users can connect (100 at most);
- in the *Testing* publishing status, a refresh token expires after **7 days**: the service must then
  be connected again;
- `gmail.metadata` and `drive.metadata.readonly` are restricted scopes: opening the application to everyone
  needs the verification of Google, with a security assessment every year. `gmail.send` and `spreadsheets` are sensitive scopes: they need the
  verification, without the assessment. The console shows the class of each declared scope.
