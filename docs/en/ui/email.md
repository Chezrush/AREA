# Emails (`@area/ui-email`)

The emails of AREA follow one template, taken from the boards of `design/emails/`. The package
`packages/ui-email` holds that template, the 35 emails and their rendering. **The server does not use
it yet** (see [the package README](../../../packages/ui-email/README.md#the-go-server)).

To see the emails in the browser: `pnpm --filter @area/ui-email preview` (`preview fr` for French), then <http://localhost:3000>. The tool sends each email you open to react.email for a spam check: sample data only.

## Anatomy

| Part | Component | Rule |
|---|---|---|
| Head, footer, 600px card | `MailLayout` | the colour of the drop repeats the type of email, which the title says in words |
| Logo and drop | `MailLogo`, `MailDrop` | the logo is a hosted image, the drop inline SVG; `MailLayout` places them |
| Words for a drawing | `MailWord` | shown only where the drawing is dropped; screen readers always read it |
| Title | `MailTitle` | one per email |
| Opening sentence | `MailText lead` | what happened, before any button |
| Data box | `MailDataBox` | the facts the reader will check |
| Button | `MailButton` | `primary`, `alert` or `ghost`; full width on a phone |
| Link in clear | `MailFallbackLink` | for when the button does not work |
| Advice | `MailNote` | under a rule, at the end |
| Code, list, figures, quote | `MailCode`, `MailList`, `MailStats`, `MailQuote` | |

Tones: `alert` (security), `action` (something to do), `info`, `done`.

## The emails

| Group | Files in `src/emails/` | Footer |
|---|---|---|
| Account | `welcome`, `email-change-confirm`, `email-change-warning`, `identity-linked`, `export-ready`, `account-disabled`, `account-reactivated`, `deletion-scheduled`, `account-deleted` | security |
| Security | `login-code`, `password-reset`, `password-changed`, `new-sign-in`, `sign-in-blocked`, `two-step-enabled`, `two-step-disabled` | security |
| AREA | `service-reconnect`, `run-failed`, `automation-paused`, `review-request` | settings link |
| Summary | `weekly-summary` | unsubscribe and settings links |
| Teams | `team-invitation`, `invitation-accepted`, `role-changed`, `removed-from-team`, `ownership-offer`, `team-deleted` | team |
| Support access | `support-access-opened`, `support-access-closed` | security |
| Back office | `backoffice-invitation`, `backoffice-approval` | internal |
| Platform and beta | `maintenance`, `incident-resolved`, `beta-invitation`, `beta-version` | status or leave link |

## Add an email

1. Add its strings to `src/locales/en.ts` and `fr.ts`; the types refuse a missing French key.
   `{name}` is a value, `**text**` is bold, `[text]` is a link.
2. Create `src/emails/<name>.tsx` with `defineMail`: typed properties, samples in both languages,
   and a body made of the blocks above.
3. Export it from `src/index.ts` and add it to `templates`: the shared tests then cover it.

## Rules the caller follows

- `run-failed`, `automation-paused`, `review-request` and `beta-version` accept `highlight`, one
  sentence for the inbox preview that replaces the general one.
- Dates, times and places are passed **already written** in the language and time zone of the
  account. The package formats counts, lists and figures only.
- Every link comes from the properties and must be an absolute `http`, `https` or `mailto` address.
- Never put a password, a token or a link that signs in without a password in an email.
- The server must refuse addresses (URLs) in user, team and AREA names, and very long names,
  before passing them here: mail clients turn an address into a link. The package only caps the
  subject at 200 characters and removes control and bidirectional characters from it.
- The result names a sender (`hello`, `support`, `summary`, `beta`, `backoffice`): the server maps it
  to a mailbox.

## What the code guarantees

Checked by `pnpm --filter @area/ui-email check`: every email renders in both languages with its plain
text, loads nothing from the network but the two images of the logo, escapes user data, keeps line breaks out of the
subject and stays under the 102 kB where Gmail cuts a message.

## Limits in mail clients

- The logo is a PNG loaded from `<assetsUrl>/brand/`, which the web client serves: `assetsUrl` is required. Where images are blocked, its alternative text shows "AREA". Clients that force their own dark mode, such as the Gmail apps, may leave the dark logo on a darkened card: a known limit. The icons and the highlight of the drop are inline SVG.

  | Client | Icons and drop |
  |---|---|
  | Apple Mail (macOS, iOS) and others that draw SVG | icons and highlight |
  | Gmail, Outlook (Windows, web), Yahoo and others that drop SVG | coloured drop, no icon; status icons become words ("Failed: …") |
  | A client that keeps SVG but drops the style sheet | icons and, for a status, the word too |

  This table states what each client is documented to support; only Chromium was tried, with the SVG
  and the style sheet removed by hand.
- The poster font loads only if `posterFontUrl` is given, and only in clients that accept web fonts
  (Apple Mail, for instance). Elsewhere titles fall back to Arial Black.
- The dark theme and the phone layout are media queries: a client that ignores them shows the light,
  600px version. Outlook on Windows also ignores rounded corners; a conditional table, added by
  `renderMail`, holds the card at 600px there.
- The boards say the title is an image in clients without web fonts; it is text here.
- Checked in Chromium only, against the boards. No test in real mail clients has been done.
