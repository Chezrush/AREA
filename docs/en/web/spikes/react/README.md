# Web front-end spike: React + Vite (SPA, TypeScript)

Exploratory, throwaway code, written to compare the front-end options before the ADR. It is not the product's web client.

Target shared by the three spikes: login (`POST /auth/login`, httpOnly cookie), list of the services from `GET /about.json`, two languages (fr/en), configurable server address. The server aimed at is the shared mock `docs/en/web/spikes/mock-server/server.mjs`.

## Exact versions (checked with `npm view <package> version` on 2026-12-01)

| Package | Version |
|---|---|
| react, react-dom | 19.3.1 |
| vite | 8.4.0 |
| @vitejs/plugin-react | 6.3.0 |
| typescript | 7.0.2 |
| i18next / react-i18next | 27.2.10 / 18.0.3 |
| @types/react / @types/react-dom | 19.3.3 / 19.3.0 |
| playwright / @axe-core/playwright (measurement only, `a11y/`) | 1.65.1 / 4.14.1 |

Environment: Node v26.13.0, npm 11.20.0, macOS.

## Commands

From the repository root:

```sh
# mock (in a separate terminal). 4184 is the static server with CSP, see below
PORT=8081 ALLOWED_ORIGIN=http://localhost:4174,http://localhost:4184 node docs/en/web/spikes/mock-server/server.mjs

cd docs/en/web/spikes/react
npm ci
npm run dev                                   # development (default Vite port)
VITE_API_URL=http://localhost:8081 npm run build
npx vite preview --port 4174 --strictPort

# a11y, XSS and CSP measurements
cd a11y && npm ci && npx playwright install chromium
node csp-server.mjs &                         # serves ../dist on :4184 with a strict CSP
BASE_URL=http://localhost:4174 node check.mjs # build served by vite preview
BASE_URL=http://localhost:4184 node check.mjs # same build, served with the CSP
```

The server address comes from `VITE_API_URL` at build time (see `.env.example`). The footer lets you change it at run time, and the new value is stored in `localStorage` (`apiUrl`). No token is stored on the client side. `localStorage` only holds `lang` and `apiUrl`, which `check.mjs` verifies.

## Measurements

| Measurement | Value | Command |
|---|---|---|
| Installed packages | 29 lines (root included, so 28 packages) | `npm ci` then `npm ls --all --parseable \| wc -l` |
| Vulnerabilities (total) | 0 | `npm audit` |
| Vulnerabilities (runtime) | 0 | `npm audit --omit=dev` |
| Build time (`tsc -b && vite build`) | median 0.30 s (1.74 / 0.29 / 0.30). The first run was a cold disk run. A 2nd series without `tsconfig.tsbuildinfo` or cache gives 0.28 / 0.30 / 0.29 | `/usr/bin/time -p npm run build` ×3 |
| Raw JS + CSS bundle | 282,203 bytes (JS 281,663, CSS 540) | `wc -c dist/assets/*` |
| Gzip JS + CSS bundle | 87,987 bytes (JS 87,622, CSS 365) | `gzip -c f \| wc -c` |
| axe-core, login page | 0 violations (critical 0, serious 0, moderate 0, minor 0) | `check.mjs`, tags wcag2a/2aa/21a/21aa/22aa |
| axe-core, login with an error displayed | 0 violations; the fields' `aria-describedby` points to the error message | same |
| axe-core, list of services (after login) | 0 violations | same |
| Strict CSP (`default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' http://localhost:8081`) | Compatible: full journey (login, list, language switch) without any CSP violation in the console | `node a11y/csp-server.mjs` + `BASE_URL=http://localhost:4184 node check.mjs` |
| XSS escaping | `<img src=x onerror=alert(1)>` (coming from `src/xss-fixture.json`) is rendered as text: 0 `<img>` injected, no `alert` | `check.mjs` |
| Session cookie | `sid` httpOnly present after login | `check.mjs` (`context.cookies()`) |
| Actual time spent | about 3 min of execution by the agent (15:30:55 → 15:33:09 for code, build and measurements), plus writing this README | `date +%T` timestamps |

The only console message noted is the expected `401` from the "wrong password" test.

## Observations

- **Easy**: with Vite and React, there is almost nothing to configure (`vite.config.ts` fits in 3 lines). JSX escapes all text by default. `useId()` generates the identifiers that link `<label>`, field and `aria-describedby`. The build produces no inline script or style, so a strict CSP passes without a nonce or `'unsafe-inline'`.
- **Dangerous API to forbid**: `dangerouslySetInnerHTML`, which a lint rule can ban (`react/no-danger` of eslint-plugin-react). `javascript:` URLs in `href` remain a risk if we inject links coming from the catalogue.
- **i18n**: i18next + react-i18next, the most widespread combination in the ecosystem. JSON resources per language, `useTranslation` hook, `{{name}}` interpolation. `escapeValue: false` must be set, because React already escapes. The `<html lang>` attribute must be updated by hand when the language changes (done in `src/i18n.ts`).
- **Less good**: React provides no router, no form handling and no data client. Each piece will have to be chosen and defended (for example a router, TanStack Query), which means as many decisions to document. The minimal bundle (≈ 88 KB gzip, including React DOM and i18next) is heavier than what a compiled framework would give.
- **Ecosystem for the workflow builder**: `@xyflow/react` (React Flow) **13.0.3** provides the graph of nodes and edges, with keyboard navigation to be verified. `@dnd-kit/core` **6.3.1** handles drag and drop and provides keyboard sensors and screen reader announcements. Both versions were read with `npm view`. These two libraries were identified but **not tested** in this spike.
- `npm ci` reports that `fsevents@2.3.3` (Vite's optional macOS dependency) has unapproved install scripts. It did not prevent the build.

## Limits

- No router: login and list are two states of the same component. A page reload loses the session on the UI side (a `GET /me` call would be needed at start-up).
- No unit tests or lint configured, and no builder tested.
- axe-core only detects some of the WCAG criteria. There was no manual keyboard test, no screen reader test and no 200% zoom.
- The measurements come from a single machine (macOS, Node 26) and are not a benchmark.
- The mock also allows the origin `http://localhost:4184` (CSP server) through its `ALLOWED_ORIGIN` variable, without changing its code.
