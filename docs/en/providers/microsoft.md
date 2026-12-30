# Microsoft

Code: `server/internal/connector/providers/microsoft/`. Personal, work and school accounts, through
Microsoft Graph.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `new_email` | action, polled (60 s, 30 s at least) | none | `message_id`, `from`, `from_name`, `subject`, `preview`, `received_at`, `url` |
| `event_starting` | action, polled (60 s, 30 s at least) | `lead_minutes` (5 to 1440, 15 if empty) | `event_id`, `title`, `start`, `end`, `location`, `url` |
| `send_email` | reaction | `to` (1 to 10 addresses separated by commas), `subject` (255 characters at most), `body` (text, 20,000 characters at most) | none |
| `create_event` | reaction | `title` (255 characters at most), `start` (`2026-12-31T09:00:00+01:00`), `duration_minutes` (1 to 1440, 30 if empty), `time_zone` (UTC if empty) | `event_id`, `url` |
| `save_file` | reaction | `folder` (`AREA/Notes`), `name` (`note.txt`), `content` (100,000 characters at most) | `file_id`, `name`, `url` |

`preview` is the start of the text of the email, 255 characters at most. `url` opens it in Outlook on
the web. The dates are in UTC.

## Detection of new emails

`connector` follows the changes of the inbox (`GET /me/mailFolders/inbox/messages/delta`, limited to the
created messages). The cursor holds the link that Microsoft Graph gives to go on, and when the newest
email seen was received. The first poll starts the tracking now: the emails already there are not
replayed. An email that arrives while it runs comes with the next poll. The external id of an event is the
id of the message, in the form that does not change when the message is moved.

Microsoft Graph can forget a tracking: it then refuses the link of the cursor (400, 404, 410, or the code
`syncStateNotFound`). It also returns at most 5,000 emails to a tracking that starts at a date. In both
cases a new tracking starts, so the emails received meanwhile are still reported. The order within a round
of changes is not known, so it starts five minutes before the newest email seen before the round, and never
before the watch began. The dates are precise to the second and an email can be listed late: starting right
after that email would lose some. `engine` drops the emails that are listed twice.

The links are followed only to `https://graph.microsoft.com/v1.0/`: the access token goes with them.

**Limits:**

- A poll reads two pages of fifty emails; the next ones follow at the next polls.
- An email moved out of the inbox by a rule, or deleted before the poll, gives no event.
- After a forgotten tracking, an email received in the same second as the newest one seen is skipped.
- A message moved into the inbox is reported only if it was received after the tracking started.

## Detection of an event about to start

At each poll, `connector` reads the events of the default calendar between now and the end of the lead
time (`GET /me/calendar/calendarView`), each occurrence of a series on its own. It does not use a delta
query: that one keeps the period of its first request, and the lead time moves with the clock. An event
is reported once, when it enters the lead time. Its external id is a digest of its id and its start, so an
event that is moved is reported again before its new start. The cursor holds the external ids found by
the last poll.

The first poll reports nothing; the events that are already that close come with the second one.

**Limits:**

- Only the default calendar is read. All-day and cancelled events are ignored.
- An event that starts while the action is not polled (service stopped, connection to authorize again) is
  not reported late.
- A poll reads at most 500 events.
- The creation of an event is not reported by itself.

## Sending an email

The email leaves from the mailbox of the connected user, as plain text, and is kept in *Sent Items*
(`POST /me/sendMail`). The addresses are checked when the workflow is saved. A value that comes from a
reference (`{{ trigger.from }}`) passes the same check when the step runs, so third-party data cannot add
a recipient past the tenth, a name or a header.

**Limits:**

- Microsoft Graph has no idempotency key for an email: one whose answer was lost can be sent twice when
  the step is retried.
- Microsoft accepts the email (202) before it delivers it: a refusal by the server of the recipient comes
  back as an email in the inbox, and the step stays successful.

## Creating an event

The event is created in the default calendar of the connected user (`POST /me/events`). `start` always
carries its offset, so the parameter names one moment; `time_zone` only says in which zone Outlook keeps
the event. The choices are the names that Microsoft documents besides those of Windows: a missing city has
another one of the same zone.

Microsoft Graph takes a local time and a zone, without the offset. In autumn, when the clocks go back, one
hour of local time happens twice and would name two moments. An event that starts or ends in that hour is
therefore sent in UTC: its moment is right, and Outlook keeps it in UTC instead of the zone asked for.

The event carries a `transactionId` made from the idempotency key of the step, which Microsoft Graph uses
to avoid creating it again when the request is repeated. If the repeated request is refused (409),
`connector` looks for the event of this transaction in its period and returns it. Microsoft does not
document its answer to a repeated request: this has been tried on a fake server only.

## Saving a file

The text is uploaded in one request (`PUT /me/drive/root:/{folder}/{name}:/content`), far below the 250 MB
that this request accepts. The folder is a path from the root of the OneDrive.

`..`, a name that starts with a dot or `~`, ends with a dot or a space, or holds one of
`" * : < > ? / \ | # %` is refused when the workflow is saved; a value that comes from a reference passes the
same check when the step runs. So `Re: hello` cannot be the name of a file.

When the name is taken OneDrive gives another one, published as `name`: nothing of the user is overwritten.

**Limits:**

- A step that is retried after a lost answer can leave a second file.
- Microsoft does not document what happens when the folder does not exist: use an existing one.

## Access

OAuth 2.0 authorization code flow with PKCE (`S256`) and a client secret, sent in the body of the token
request. The `common` endpoint takes personal accounts and those of any organization.
`prompt=select_account` lets the user choose the account.

| Scope | Why |
| --- | --- |
| `offline_access` | get a refresh token, to act when the user is away |
| `User.Read` | read the id and the address of the account, to name the connection |
| `Mail.Read` | read the sender, the subject and the preview of the new emails; `Mail.ReadBasic` gives no preview |
| `Mail.Send` | send an email in the name of the user |
| `Calendars.ReadWrite` | read the events about to start, create one; it includes `Calendars.Read` |
| `Files.ReadWrite` | save a file; Microsoft has no permission limited to one chosen folder for this request |

All of them are delegated permissions: the application only acts for a user who agreed. The product
never reads the whole body or the attachments of an email.

Each refresh gives a new refresh token, which replaces the previous one. An organization can forbid its
users to accept an application, or keep that for its administrators: the connection then fails as a
refused consent.

## Failures

| Microsoft answers | Outcome |
| --- | --- |
| 401, or a refresh refused with `invalid_grant` or `interaction_required` | the connection must be authorized again |
| 429, or 503 with `Retry-After` | retried after `Retry-After`, or after 30 s |
| any other 5xx, network error, unreadable answer | `provider.unavailable`, retried |
| 403 (missing permission, rule of the organization) and any other status | `provider.rejected`, not retried |

**Limit:** an organization can ask for more than the sign-in, such as a second factor or a known device
(conditional access). Microsoft Graph then answers 403 `insufficient_claims`, and `connector` does not
replay the challenge that comes with it: the step or the poll fails (`provider.rejected`) for as long as the
rule applies to the account.

Outlook allows an application 10,000 requests per 10 minutes and 4 at the same time for each mailbox.

## Disconnection

The product deletes its tokens and pauses the workflows that use the service.

**Limit:** the product does not ask Microsoft to revoke the access. The application stays in the list of
those that the account allows, where the user can remove it.

## Setting up the application

This is done once by hand in the [Microsoft Entra admin center](https://entra.microsoft.com); nothing in
the repository does it.

1. Under *App registrations*, register an application for *Any Entra ID Tenant + Personal Microsoft
   accounts*. Another type does not work with the `common` endpoint for everyone.
2. Under *Authentication*, add the platform *Web* with the value of `CONNECTOR_OAUTH_REDIRECT_URL`
   (locally `http://localhost:8080/api/v1/oauth/callback`), and the one of each deployed server. HTTPS is
   required except for `localhost`. The web and the mobile clients share it: the provider always answers
   to the server.
3. Under *API permissions*, add the delegated permissions of Microsoft Graph listed above.
4. Under *Certificates & secrets*, create a client secret. Copy its **value** (not its id) and the
   *Application (client) ID* to `MICROSOFT_CLIENT_SECRET` and `MICROSOFT_CLIENT_ID` in
   `server/cmd/connector/.env`. The secret expires at the date chosen there: plan its renewal.

Users of other organizations can be unable to accept an application whose publisher is not verified.
