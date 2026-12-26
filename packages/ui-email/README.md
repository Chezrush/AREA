# AREA emails (`@area/ui-email`)

The emails of AREA, written with [React Email](https://react.email): the blocks every email is built
from, the 35 emails of the design boards in English and French, and their rendering to HTML and
plain text. Guide: [`docs/en/ui/email.md`](../../docs/en/ui/email.md).

## Commands

| Command | Effect |
|---|---|
| `pnpm --filter @area/ui-email run export` | writes every email, filled with sample data, to `packages/ui-email/dist/{en,fr}/` as `.html` and `.txt` |
| `pnpm --filter @area/ui-email check` | types, Biome and tests |

`run export` takes an output directory as an optional argument: `node scripts/export.ts /tmp/emails`.

## Use

```ts
import { loginCode, renderMail, toLang } from '@area/ui-email';

const { sender, subject, html, text } = await renderMail(
  loginCode,
  { address, assetsUrl, code: '482 913', minutes: 10, session },
  toLang(account.locale),
);
```

`assetsUrl` is the address of the web client, which serves the images and the poster font under
`/brand/`; `scripts/assets.ts` draws them when the web client is built.

## Preview

```sh
pnpm --filter @area/ui-email preview        # http://localhost:3000, sample data in English
pnpm --filter @area/ui-email preview fr 3010
```

The list on the left holds the 35 emails. The images and the poster font are served from the preview
itself: to test a real mailbox, set `AREA_PREVIEW_ASSETS` to a public address that serves them. **Opening an email sends its HTML and text to react.email** for a spam check, and the "Send"
button sends it through the same service: use sample data only.

## The Go server

The server does **not** use this package today: it sends the plain text templates of
`server/internal/identity/mail`. The exported files are previews filled with sample data, not Go
templates, so they cannot be dropped into the server as they are. Two ways to connect them, neither
of them built:

1. a Node process that renders on demand (`renderMail`) and that the server calls;
2. a second export that puts `{{.Field}}` markers in place of the data, parsed by `html/template`.
   This only suits the emails without lists, plurals or optional blocks, and the link check of this
   package would have to accept the markers.

In both cases the server would also have to send `multipart/alternative` (it sends `text/plain` only).
