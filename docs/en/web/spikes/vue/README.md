# Web front-end spike: Vue 3 + Vite (SPA, TypeScript)

Exploratory code for the front-end comparison (Plan milestone). It is not the product's client.

## Exact versions used

| Package | Version | Role |
|---|---|---|
| vue | 3.5.46 | runtime |
| vue-i18n | 11.4.24 | i18n (the ecosystem's official library, Composition API, `legacy: false`) |
| vite | 8.4.0 | build / dev |
| @vitejs/plugin-vue | 6.1.0 | `.vue` SFCs |
| typescript | 6.0.3 | typing (see "Difficulties": 7.0.2 is incompatible with vue-tsc) |
| vue-tsc | 3.3.14 | SFC type checking |
| playwright / @axe-core/playwright | 1.65.1 / 4.14.1 | measurements (`a11y/` folder, outside the product) |

Node v26.13.0, macOS (darwin).

## What the spike does

- `src/components/LoginForm.vue`: `<label>` on every field, `aria-invalid` + `aria-describedby` pointing to the error message, `POST /auth/login` with `credentials: 'include'` (httpOnly cookie set by the server, no token in JS or in localStorage). Demo: `demo` / `demo-password`.
- `src/components/ServiceList.vue`: `GET /about.json`, list of services with actions and reactions (h1 > h2 > h3).
- `src/i18n.ts`, `src/locales/{fr,en}.json`: two languages, selector, `html[lang]` updated, choice remembered in localStorage. No displayed text outside the translation files (apart from the language names "Français"/"English", deliberately in their own language).
- `src/api.ts`: server address = `VITE_API_URL` at build time, overridden by a field saved in localStorage (`area.apiUrl`).
- `src/fixtures/xss.json`: string `<img src=x onerror=alert(1)>` displayed through `{{ }}` interpolation.

## Commands

```sh
cd docs/en/web/spikes/vue
npm ci
npm run dev                                   # http://localhost:5173
VITE_API_URL=http://localhost:8082 npm run build
npx vite preview --port 4175 --strictPort

# mock server (from the repository root)
PORT=8082 ALLOWED_ORIGIN=http://localhost:4175 node docs/en/web/spikes/mock-server/server.mjs

# a11y / XSS / CSP measurements
cd a11y && npm ci && npx playwright install chromium
BASE=http://localhost:4175 node check.mjs     # with vite preview OR with the CSP server:
node csp-server.mjs                           # serves ../dist on 4175 with the strict CSP
```

## Measurements (2026-12-01, actually obtained)

| Measurement | Value | Command |
|---|---|---|
| Installed packages | 58 lines | `npm ci` then `npm ls --all --parseable \| wc -l` |
| Vulnerabilities (total) | 0 (critical 0, high 0, moderate 0, low 0) | `npm audit` |
| Vulnerabilities (runtime) | 0 | `npm audit --omit=dev` |
| Build time (includes `vue-tsc --noEmit`) | 0.77 s / 0.97 s / 0.82 s → **median 0.82 s** | `/usr/bin/time -p npm run build` ×3 |
| JS bundle | 135,360 B raw / 48,494 B gzip | `wc -c` / `gzip -c f \| wc -c` |
| CSS bundle | 953 B raw / 528 B gzip | same |
| **Total JS+CSS** | **136,313 B raw / 49,022 B gzip** | sum of the two lines |
| axe - login | 0 violations | `node a11y/check.mjs` (tags wcag2a, wcag2aa, wcag21a, wcag21aa, best-practice) |
| axe - login with errors displayed | 0 violations; `aria-describedby="username-error"` present | same |
| axe - list of services (after login) | 0 violations | same |
| Strict CSP | 0 `securitypolicyviolation` violations, empty console, full journey OK (login, list, language switch) | `node a11y/csp-server.mjs` + `check.mjs` |
| `new Function` in the bundle | 0 occurrences | `grep -c "new Function" dist/assets/*.js` |
| XSS | rendered as text: `textContent` = the string, 0 `<img>` in the DOM, 0 `alert` dialogs | `check.mjs` |
| Token on the JS side after login | `document.cookie` = `""` (httpOnly), localStorage only holds `area.locale` | `check.mjs` |
| Server address at run time | field → `http://localhost:9999`, persists after reload, login shows "Serveur injoignable" (server unreachable) | one-off Playwright script (not kept) |
| Time spent | ≈ 4 min according to the system clock (`date`: 15:30:55 at the start, 15:34 before writing the README), plus the writing | `date +%T` |

CSP used: `default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self' http://localhost:8082`.

## Observations

**Easy**
- The `.vue` SFC + `<script setup lang="ts">`: little code for an accessible form; a conditional `:aria-describedby` is written naturally.
- `{{ }}` interpolation is escaped by default. The dangerous API is **`v-html`** (equivalent of `innerHTML`): to be forbidden by lint (`eslint-plugin-vue`, rule `vue/no-v-html`) if Vue is chosen.
- Strict CSP: the Vite build produces no inline script or inline style (CSS in a file), and vue-i18n 11 uses JIT message compilation by default (AST, no `new Function`) even with the `esm-bundler` build that embeds the compiler. Observed result: no `unsafe-eval` needed. The Vue template is compiled at build time by `@vitejs/plugin-vue` (runtime without a compiler).
- Very fast build (< 1 s, type checking included).

**Hard / points of attention**
- **TypeScript 7.0.2 (`latest` tag) breaks vue-tsc 3.3.14**: `ERR_PACKAGE_PATH_NOT_EXPORTED: './lib/tsc'` (vue-tsc depends on the JS API of `tsc`, which is absent from native TS 7; its peerDependency `typescript >=5.0.0` does not prevent it). Workaround: pin `typescript@6.0.3`. To watch in CI.
- `@axe-core/playwright` requires a page created by `browser.newContext()` (error otherwise): a tooling detail.
- 48 KB gzip bundle for one screen: vue (~runtime) + vue-i18n with the message compiler. Precompiling with `@intlify/unplugin-vue-i18n` (11.2.9) would allow the lighter runtime-only build: not tested.

**Ecosystem for the workflow builder** (`npm view` versions of the day)
- `@vue-flow/core` 1.48.2 (peer `vue ^3.3.0`): node/edge graph editor, Vue port of React Flow. Suited to the builder (trigger → condition → reactions). Keyboard accessibility of the graph not evaluated here.
- `vuedraggable`: `latest` = 2.24.3 (**Vue 2**); the Vue 3 version is under the `next` tag = 4.1.0. Maintained alternative: `vue-draggable-plus` 0.6.1. For a linear builder (reorderable list of reactions), a list + "move up/move down" buttons would be simpler to make accessible.
- Other idiomatic pieces not used here: `vue-router`, `pinia`.

## Limits of the spike

- One screen per state (no router); no unit tests or lint configured.
- Automatic axe measurements only: no screen reader test and no manual contrast check (palette chosen at ≥ 4.5:1 but not measured by a dedicated tool other than axe).
- The server is the shared Node mock, not the Go server; the `SameSite=Lax` cookie works here because everything is on `localhost`.
- The CSP test relies on listening to `securitypolicyviolation` and the Chromium console (Playwright), on a single browser.
- The time spent measured does not include writing this README.
