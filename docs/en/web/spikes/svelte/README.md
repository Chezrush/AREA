# Web front-end spike: Svelte 5 + Vite (pure SPA)

Exploratory, throwaway code, for the front-end comparison (future ADR). It is **not** the product's client.
Option tested: Svelte 5 as an SPA, create-vite `svelte-ts` template. SvelteKit is deliberately left out, because the subject discourages full-stack frameworks.

## Exact versions (lockfile `package-lock.json`)

| Package | Version |
|---|---|
| svelte | 5.59.2 |
| vite | 8.4.0 |
| @sveltejs/vite-plugin-svelte | 7.3.2 |
| typescript | 6.0.3 |
| svelte-i18n (only runtime dependency) | 4.0.1 |
| create-vite (scaffolding) | 9.4.0 |
| Measurement: playwright / @axe-core/playwright | 1.65.1 / 4.14.1 |
| Node / npm | v26.13.0 / 11.20.0 |

## What the spike does

- **Login** (`src/lib/Login.svelte`): `<label>` fields, `POST /auth/login` with `credentials: 'include'`. The session relies on the httpOnly `sid` cookie set by the server, and no token is stored on the JS side. Errors are linked to the field through `aria-describedby` and `aria-invalid`, with a correction suggestion. Demo credentials: `demo` / `demo-password`.
- **Catalogue** (`src/lib/Services.svelte`): `GET /about.json`, then the list of services with their actions and reactions. Nothing is hard-coded.
- **fr/en i18n** (`src/lib/i18n.ts`, `src/locales/*.json`) with **svelte-i18n**. The language selector also updates `<html lang>`. No displayed text outside the translation files, except the initial `<title>` "AREA", which is the product name.
- **Server address** (`src/lib/api.ts`, `src/lib/ServerUrl.svelte`): `VITE_API_URL` at build time (default `http://localhost:8080`), editable at run time and stored in `localStorage` (`area.apiUrl`). The URL is not a secret.
- **XSS test**: the string `<img src=x onerror=alert(1)>` comes from `src/xss-fixture.json` and is displayed with `{fixture.payload}`.

## Commands

From the repository root:

```sh
# shared mock server
PORT=8083 ALLOWED_ORIGIN=http://localhost:4176 node docs/en/web/spikes/mock-server/server.mjs

cd docs/en/web/spikes/svelte
npm ci
npm run dev                                   # dev (default Vite port)
VITE_API_URL=http://localhost:8083 npm run build
npx vite preview --port 4176 --strictPort

# a11y / XSS measurements (preview + mock running)
cd a11y && npm ci && npx playwright install chromium
BASE=http://localhost:4176 API=http://localhost:8083 node measure.mjs

# CSP test: stop the preview, then serve dist/ with a strict CSP on the same port
PORT=4176 node csp-server.mjs   # then rerun measure.mjs
```

## Measurements (obtained on 2026-12-01, macOS, on this machine)

| Measurement | Value | Command |
|---|---|---|
| Installed packages | 80 lines (root included, so 79 packages) | `npm ci` then `npm ls --all --parseable \| wc -l` |
| Vulnerabilities (total) | 2 moderate, 0 high or critical | `npm audit` |
| Vulnerabilities (runtime) | 2 moderate: esbuild ≤ 0.24.2 (GHSA-67mh-4wv8-2f99), pulled in by svelte-i18n 4.0.1 | `npm audit --omit=dev` |
| Build time | 0.34 s median (runs: 1.05 / 0.33 / 0.34 s) | `/usr/bin/time -p npm run build` × 3 |
| JS+CSS bundle | 112,257 B raw, 38,160 B gzip (JS 111,283 / 37,630, CSS 974 / 530) | `wc -c` and `gzip -c f \| wc -c` on `dist/assets/*` |
| axe-core, login page | 0 violations (tags wcag2a, wcag2aa, wcag21a, wcag21aa) | `node a11y/measure.mjs` |
| axe-core, login with an error displayed | 0 violations | same |
| axe-core, list of services (after login) | 0 violations | same |
| Svelte compiler a11y warnings | 0 (neither at build nor in svelte-check) | `npm run build`, `npx svelte-check --tsconfig ./tsconfig.app.json` (0 errors, 0 warnings) |
| Strict CSP | Works: login, catalogue and language switch OK, 0 CSP messages in the console | `a11y/csp-server.mjs` (`default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' http://localhost:8083`) then `measure.mjs` |
| XSS escaping | Rendered as text: 0 `<img>` injected, no `alert` | `measure.mjs` (`textContent` of `#xss-output`, count of `img`, listening to `dialog`) |
| Session | `sid` cookie with `httpOnly=true`. `localStorage` only holds `area.locale` and `area.apiUrl` | `measure.mjs` |
| Time spent | About 5 min of system clock (15:30:55 → ~15:36 according to `date`), README included | `date` |

The only console message is the expected 401 from the "wrong password" test.
Limit of the CSP measurement: listening for violations was not validated with a negative control (a page that deliberately violates the CSP).

## Observations

- **What was easy**: with runes (`$state`, `$props`), components stay short. `{#await}` covers the loading, success and error states of the catalogue without a library. The build is very fast and svelte-check passes without configuration. The compiler itself reports some a11y defects (missing label, etc.) as soon as they are written: here, 0 warnings.
- **Escaping**: `{expr}` always escapes the content. The dangerous API is `{@html expr}`, which inserts raw HTML. It will have to be forbidden by a lint rule (eslint-plugin-svelte `svelte/no-at-html-tags`, not installed in this spike) and checked in review.
- **CSP**: the Vite build produces an external `<script type="module">` and an external CSS sheet, with no inline script or style. This spike tested neither Svelte transitions nor animations against `style-src 'self'`.
- **i18n, svelte-i18n 4.0.1** (peer `svelte ^3 || ^4 || ^5`): the library works with Svelte 5 thanks to stores (`$_`, `$locale`), with ICU messages (intl-messageformat). It has two flaws:
  - it ships its extraction CLI tool (esbuild 0.19.12, cli-color, es5-ext) in its **runtime dependencies**. Hence the 2 moderate "runtime" vulnerabilities of `npm audit --omit=dev` and postinstall scripts blocked by npm. This code does not reach the bundle, but it bloats the tree and the audit;
  - it weighs heavily in the 111 kB bundle: the exact weight of intl-messageformat was not measured.

  Alternative to evaluate: a small in-house module on `$state`, or another library. Choice not settled.
- **Ecosystem for the workflow builder**:
  - `@xyflow/svelte` (Svelte Flow) **2.0.3**, peer `svelte ^5.25.0`: nodes and edges, from the same family as React Flow;
  - `svelte-dnd-action` **0.9.81**, peer `svelte >=3.23.0 || ^5.0.0-next.0`: list drag and drop, with screen reader announcements according to its documentation.

  Neither was integrated or tested here, notably for the keyboard use required by the subject.
- **Overall ecosystem**: smaller than React's (fewer component libraries and online answers). Some libraries still use the Svelte 3/4 stores API, like svelte-i18n.

## Limits of the spike

- No router (conditional display `{#if user}`), no unit tests, no ESLint lint, no session check through `/me` on reload.
- axe-core only covers some of the WCAG AA criteria. No manual keyboard or screen reader test was done.
- Measurements on a single machine. The build time only covers a tiny application.
- Neither Svelte Flow nor svelte-dnd-action was prototyped.
