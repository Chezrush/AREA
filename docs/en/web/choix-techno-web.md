# Choosing the web client technology: React vs Vue vs Svelte vs Next.js

- **Status**: Proposed, to be validated by the group
- **Date**: 2026-12-01
- **Scope**: web client only. The mobile client has its own document,
  [`../mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md) (ADR 0002: Expo, Proposed).

> **Recommendation: React 19 + Vite 8 (SPA, TypeScript).** Reasoning in § 6. The three SPAs
> went through the same target with the same security and accessibility results. What sets them apart:
> the ecosystem for the workflow builder and the maturity of i18n.
>
> **Next.js (SSR + BFF)**, considered by the group, was measured the same day (§ 3 bis). **Group
> decision on 2026-12-08: React + Vite as an SPA, Next.js rejected for this project** ([ADR 0005](../adr/0005-client-web.md),
> trade-off scenario TC-06).

## 1. Context and constraints (`area-project.pdf`)

- The web client handles presentation and interaction. Business logic stays on the Go server
  (ADR 0001). **Full-stack** frameworks are strongly discouraged ("*Full-stack frameworks are
  strongly discouraged*"). Nuxt and SvelteKit in server mode were not tested. **Next.js was tested
  at the group's request** (§ 3 bis), in a limited use: SSR + BFF with no business logic.
- The **builder** (nodes and data mapping) exists **only on the web**, and must be usable
  with the keyboard.
- WCAG AA, at least **2 languages** across the whole main journey, catalogue read from `about.json`
  (never hard-coded), OpenAPI contract.
- Security: tokens never exposed to JavaScript, third-party content (issue titles, email
  subjects) rendered without being executed.

## 2. Options tested and protocol

Three time-boxed spikes, **same target, same mock server, same measurement protocol**:

- a login page (**httpOnly** session cookie, no token in `localStorage`);
- `GET /about.json` and the list of services;
- two languages (fr, en);
- the server address configurable at build time (`VITE_API_URL`) and at run time.

The shared mock server is [`spikes/mock-server/server.mjs`](spikes/mock-server/server.mjs) (Node,
no dependencies).

| Option | Versions measured | Spike |
|---|---|---|
| React + Vite | react 19.3.1, vite 8.4.0, TypeScript 7.0.2, i18next 27.2.10 + react-i18next 18.0.3 | [`spikes/react/`](spikes/react/README.md) |
| Vue + Vite | vue 3.5.46, vite 8.4.0, TypeScript 6.0.3, vue-i18n 11.4.24 | [`spikes/vue/`](spikes/vue/README.md) |
| Svelte + Vite (SPA, no SvelteKit) | svelte 5.59.2, vite 8.4.0, TypeScript 6.0.3, svelte-i18n 4.0.1 | [`spikes/svelte/`](spikes/svelte/README.md) |

The versions are those of the npm registry on 2026-12-01 (`npm view <package> version`). **Angular**
(22.3.0 in the registry the same day) was considered but **not tested**, for lack of time. It is rejected
for this project in § 7, with an explicit reservation.

## 3. Measurements (actually obtained, Apple M2 Max machine, 2026-12-01)

| Measurement | React | Vue | Svelte | Command |
|---|---|---|---|---|
| Installed packages (`npm ls` lines, root included) | 29 | 58 | 80 | `npm ci && npm ls --all --parseable \| wc -l` |
| `npm audit` vulnerabilities (total / runtime) | 0 / 0 | 0 / 0 | **2 moderate / 2 moderate** (esbuild 0.19.12, GHSA-67mh-4wv8-2f99, dependency of the svelte-i18n CLI, absent from the bundle) | `npm audit`; `npm audit --omit=dev` |
| Build, median of 3 runs | 0.30 s | 0.82 s | 0.34 s | `/usr/bin/time -p npm run build` |
| JS + CSS bundle, raw / gzip | 282,203 / 87,987 B | 136,313 / 49,022 B | 112,257 / 38,160 B | sum of `dist/`, `gzip -c f \| wc -c` |
| axe-core violations (login, failed login, list) | 0 | 0 | 0 (+ 0 compiler a11y warnings) | `cd spikes/<option>/a11y && node <script>` (see each README) |
| Strict CSP (`script-src 'self'; style-src 'self'`) | compatible | compatible (vue-i18n 11 does not require `unsafe-eval`) | compatible | build served with the CSP header, Playwright console |
| String `<img src=x onerror=alert(1)>` displayed | rendered as text | rendered as text | rendered as text | spike's Playwright test |
| HTML injection API to forbid in review | `dangerouslySetInnerHTML` | `v-html` | `{@html}` | - |
| Time spent on the spike | ~3 min | ~4 min | ~5 min | agents' timestamps |

**Honest reading of the measurements:**

- **Builds are not strictly comparable.** React (`tsc -b && vite build`) and Vue (`vue-tsc --noEmit &&
  vite build`) include the type check. The Svelte build (`vite build`) does not: it is in
  `npm run check`, which was not timed. All three stay under one second, so the criterion does not
  separate them.
- **Bundle**: React is the heaviest (88 KB gzip, about 2.3 times Svelte). For an authenticated
  application loaded once, the gap is real but secondary.
- **0 axe violations** does not prove WCAG AA conformance: axe covers only some of the criteria. The
  builder, the hardest part to make keyboard-friendly, was not prototyped.
- **Spike time**: carried out by AI agents from the same brief. They do **not** measure the group's
  learning curve.
- **TypeScript 7** breaks `vue-tsc` 3.3.14 (`ERR_PACKAGE_PATH_NOT_EXPORTED`). The Vue spike had to pin
  TypeScript 6.0.3. The Svelte spike uses `^` ranges instead of exact versions: to be fixed if it
  were chosen.

## 3 bis. Next.js 16 (SSR + BFF), measured at the group's request

Spike: [`spikes/nextjs/README.md`](spikes/nextjs/README.md). next 16.4.6, App Router. A BFF route handler
relays the httpOnly `sid` cookie to the mock server, the list is rendered with SSR from `/about.json`,
fr/en i18n through a simple dictionary (next-intl not tested), Go server URL through `AREA_API_URL`.

| Measurement | Next.js | Reminder: React + Vite |
|---|---|---|
| Packages (`npm ls`) | 30 | 29 |
| `npm audit` (total / runtime) | 0 / 0 | 0 / 0 |
| Build | 3.98 s (**1 run only**) | 0.30 s (median of 3) |
| Client JS, raw / gzip | 572,131 / 175,897 B (`.next/static/**/*.js`) | 282,203 / 87,987 B |
| `next start` server memory | ~108 MiB idle, ~128 MiB after login + SSR | not applicable (static files) |
| axe-core | **1 serious violation** (`document-title`, page title missing) on every screen, not fixed | 0 |
| XSS | text escaped | text escaped |
| Strict CSP | **not measured** | compatible |

**Not proven**: CSP, `aria-describedby` after a failed login (read as null although the code sets it,
not investigated), switching to English (the measurement script reads the page too early).

**What Next.js brings**: SSR (first render done by the server) and a BFF that keeps the session cookie
on the Next server side. **What it costs for AREA**: one more Node container (~108 MiB) instead of
static files, client JS twice as heavy on this spike, and above all a **boundary to defend**: the BFF
must remain a relay (session + proxy) with no business rule at all, otherwise we contradict the
subject. SSR brings little to an authenticated application with no search-engine visibility concern. The
builder remains a client component (`@xyflow/react` works the same way).

**Matrix note (same weights as in § 5)**: security 4 (CSP not measured), a11y 4 (1 violation that is easy to
fix), i18n 3 (no library tested), builder 5, learning 4 (assumption), bundle 1, build 3,
mobile sharing 5 → **395 / 500**. The matrix does not score the "full-stack framework discouraged" risk,
which is **qualitative and decisive**: it is for the group to accept it or not.

## 4. Security compared

| Axis | React | Vue | Svelte |
|---|---|---|---|
| Escaping by default | Yes (JSX). Verified on the spike | Yes (`{{ }}` interpolation). Verified | Yes. Verified |
| HTML escape hatch | `dangerouslySetInnerHTML` (explicit name, easy to forbid with lint) | `v-html` (`vue/no-v-html` rule of eslint-plugin-vue) | `{@html}` (no default rule known to us) |
| Session storage | Identical for all three: httpOnly cookie set by the server, `credentials: 'include'`. **No token accessible to JS**, verified by test (`document.cookie` and `localStorage`) | | |
| Strict CSP | Compatible | Compatible | Compatible |
| Dependency surface (spike) | **Smallest** (29) | 58 | 80, including 2 moderate vulnerabilities inherited from the i18n library |

Security conclusion: all three frameworks escape by default and support a strict CSP. The measured
difference comes from the **dependency surface**, in React's favour on this spike. As for the server
(§ 7 of `docs/en/server/choix-techno-serveur.md`), this is the axis we judge decisive.

## 5. Weighted matrix

**Proposed** weights, **to be validated by the group**. Scores from 1 to 5, each justified by a
measurement (§ 3) or a dated source.

| Criterion | Weight | React | Vue | Svelte | Justification |
|---|---:|---:|---:|---:|---|
| Security (deps, audit, escaping, CSP) | 25 | 5 | 5 | 4 | Svelte: 2 moderate vulnerabilities through svelte-i18n. The rest is identical |
| Accessibility (axe on the spike) | 15 | 5 | 5 | 5 | 0 violations everywhere |
| i18n (library maturity) | 10 | 5 | 5 | 3 | i18next and vue-i18n with no alert. svelte-i18n drags in an old esbuild version |
| Workflow builder ecosystem | 20 | 5 | 4 | 4 | `@xyflow/react` 13.0.3 is the original library. `@vue-flow/core` 1.48.2 and `@xyflow/svelte` 2.0.3 exist. Vue trap: `vuedraggable@latest` targets Vue 2. **None was tested** |
| Learning curve and documentation | 15 | 4 | 4 | 3 | **Assumption**: the group's familiarity is not documented. Svelte 5 (runes) is recent, with fewer resources |
| Bundle size | 5 | 2 | 4 | 5 | 88 / 49 / 38 KB gzip |
| Build time | 5 | 5 | 4 | 5 | All under one second, not strictly comparable |
| Code shareable with mobile | 5 | 5 | 2 | 2 | ADR 0002 proposes Expo (React Native): same component model, TypeScript, and shareable non-visual logic (API client, i18n keys). Vue and Svelte bring nothing here |
| **Total (out of 500)** | 100 | **470** | **440** | **390** | |

**Sensitivity**: with equal weights, the ranking stays React (36) > Vue (33) > Svelte (31). Vue would
only overtake React if bundle size were given much more weight and the builder much less.
**The React / Vue gap is small**: the choice is defended on the builder, not on a massive gap.

## 6. Recommendation

**React 19 + Vite 8, SPA in TypeScript**, with react-i18next. Reasons:

1. **Builder**: it is the riskiest web piece (canvas or list, key mapping, keyboard). The reference
   library (`@xyflow/react`) is native to React. It is the heaviest criterion after
   security.
2. **Measured security**: 0 vulnerabilities, the smallest dependency surface of the three spikes,
   httpOnly cookie verified, strict-CSP compatible.
3. **Mature i18n** and **0 axe violations** on the tested journey.
4. Accepted cost: the **heaviest bundle** (88 KB gzip).

## 7. Alternatives rejected *for this project*

- **Vue 3 + Vite**: a very close choice (440 / 500). Rejected because the builder ecosystem is a
  community port and the spike ran into a toolchain incompatibility (TypeScript
  7 / vue-tsc). *With Vue, the product would be the same for the user. The bundle would be about 45%
  lighter, but the builder would rely on Vue Flow and the TypeScript versioning would have to be
  watched in CI.*
- **Svelte 5 (SPA)**: the lightest. Rejected because of the i18n library (inherited vulnerabilities) and a
  smaller ecosystem for the builder. *With Svelte, the client would be the fastest to load, but
  we would probably have to write our own i18n module.*
- **Angular**: not tested. Rejected because it imposes more structure for a deliberately thin client
  (the logic is on the server), and because there was no time for a fair spike. **Reservation**: this
  rejection is not backed by a measurement.
- **Next.js (SSR + BFF)**: measured (§ 3 bis, 395 / 500). **Rejected by the group on 2026-12-08** *for this
  project*: the subject discourages full-stack frameworks, SSR brings almost nothing behind a
  login, and it adds a Node container. *With Next.js, the first render would be done on the server side
  and the cookie would stay in the BFF, but the jury could ask us to prove that no business rule
  lives there.* **If the group keeps it anyway**, the rule "BFF = relay only" must be documented
  in ADR 0005 and checked in review (hypothesis not retained).
- **Nuxt, SvelteKit in server mode**: not tested, same reservations as Next.js.

## 8. Limits and next steps

- No builder prototype: first spike to do at the MVP (task in `../plan/taches.md`).
- Spikes carried out by AI agents (declared in the AI section of the README). Each member must be able to
  rerun the commands and defend the figures.
- The group's real familiarity with each framework remains to be filled in. It may change the
  "learning curve" score.
- An ADR will be written once the recommendation is validated: [`../adr/0005-client-web.md`](../adr/0005-client-web.md).
