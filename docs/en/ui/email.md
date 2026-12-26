# Emails (`@area/ui-email`)

The emails of AREA follow one template, taken from the boards of `design/emails/`. The package
`packages/ui-email` holds that template, the 35 emails and their rendering. **The server does not use
it yet** (see [the package README](../../../packages/ui-email/README.md#the-go-server)).

To see the emails in the browser: `pnpm --filter @area/ui-email preview` (`preview fr` for French), then <http://localhost:3000>. The tool sends each email you open to react.email for a spam check: sample data only.

## Anatomy

| Part | Component | Rule |
|---|---|---|
| Head, footer, 600px card | `MailLayout` | the colour of the drop repeats the type of email, which the title says in words |
| Logo and drop | `MailLogo`, `MailDrop` | hosted PNG images; `MailLayout` places them |
| Words for an icon | `MailWord` | hidden on screen, read by screen readers and kept in the plain text |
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
text, loads nothing but the images and the font of `<assetsUrl>/brand/`, holds no inline SVG, escapes user data, keeps line breaks out of the
subject and stays under the 102 kB where Gmail cuts a message.

## Limits in mail clients

- Images and the poster font are loaded from `<assetsUrl>/brand/`, which the web client serves (the PNGs are drawn when it is built): `assetsUrl` is required and must be **public**. Gmail fetches images through Google's servers, so a test sent with a `localhost` address shows no image.
- Where images are blocked, the logo shows "AREA"; the icons and the drop disappear, and the words of the status icons stay hidden. The title and the text of each line must carry the meaning.
- Checked in Chromium only. Apart from what a test showed before this change, no version of the email has been checked in Gmail, Outlook or Apple Mail.
- Gmail and Outlook do not load web fonts: titles fall back to Impact, then Arial Black. Only clients that accept web fonts, such as Apple Mail, show the poster font.
- Gmail ignores the dark theme: it shows the light email. Its apps may then force their own dark mode, which can leave the dark logo and icons on a darkened card.
- In the dark theme, backgrounds are also written as gradients and `[data-ogsc]` rules, so that Outlook does not recolour them. **Not verified in Outlook.**
- The dark theme and the phone layout are media queries: a client that ignores them shows the light, 600px version. Outlook on Windows also ignores rounded corners; a conditional table, added by `renderMail`, holds the card at 600px there.
- The boards say the title is an image in clients without web fonts; it is text here.
