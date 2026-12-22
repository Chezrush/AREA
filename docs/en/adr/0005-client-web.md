# ADR 0005: Web client: React + Vite (SPA)

- **Status**: Accepted
- **Date**: 2026-12-08 (proposed on 2026-12-01)
- **Deciders**: raph (gigabyteZ390), gab, jerem (R0GW1N), val (Chezrush), group decision on 2026-12-08
- **Milestone**: Plan
- **Supersedes**: -
- **Superseded by**: -
- **Updated**: 2026-12-14, what was built (last section); the decision does not change

## Why this decision deserves an ADR

The web framework determines the builder library (the only interface to create workflows),
the i18n and a11y tooling, the npm dependency surface of the product and part of CI. Changing it
after the MVP forces a rewrite of the whole client, builder included.

## Context

Thin client: the business logic is on the Go server (ADR 0001), and the contract is OpenAPI. The subject
discourages full-stack frameworks. We need WCAG AA, two languages, a catalogue read from
`about.json`, and tokens never exposed to JavaScript.

## Real alternatives

Three spikes on the same target, with measurements (`docs/en/web/choix-techno-web.md`, section 3): **React + Vite**,
**Vue 3 + Vite**, **Svelte 5 + Vite (SPA)**. Angular considered, not tested. **Next.js 16 (SSR + BFF)**, considered by the group, was measured (395 / 500, 1 axe violation,
client JS 176 KB gzip, Node container ~108 MiB). The subject discourages full-stack frameworks: if it were chosen, the BFF
would stay a relay (session + proxy) with no business rule. Nuxt and SvelteKit in server mode not tested.

## Decision

**React 19 + Vite 8, TypeScript SPA, react-i18next.** Session through an httpOnly cookie set by the server
(`credentials: 'include'`), no token in `localStorage`. `dangerouslySetInnerHTML` is forbidden by
lint (`react/no-danger`). Strict CSP served by the web container.

**Next.js is not chosen, for this project** (trade-off scenario TC-06,
[`docs/en/plan/scenarios-qualite.md`](../plan/scenarios-qualite.md)):

1. The subject strongly discourages full-stack frameworks and puts all the business logic on the Go server.
   With Next.js, a second server (the BFF) sits between the browser and the API, and we would have to prove
   in review and then in front of the jury that it carries no business rule. A SPA has no server of its own: the
   boundary is clear by construction.
2. Its two benefits matter little for AREA. SSR speeds up the first render and search indexing, which is
   not an issue for an application behind a login. Keeping the session out of JavaScript is also achieved
   with the httpOnly cookie set by the Go server (shown by the React spike).
3. It costs more on what is measured: client JS twice as heavy (176 KB against 88 KB gzip), one more
   Node container (~108 MiB) instead of static files, strict CSP not demonstrated.

What we lose by ruling it out: no server-side rendering, so a first render that waits for JavaScript
to load.

## Accepted consequences

- **Positive**: `@xyflow/react` available for the builder. Smallest measured dependency surface
  (29 packages, 0 vulnerabilities). Mature i18n. 0 axe violations on the tested journey.
- **Negative**: the heaviest bundle of the three (88 KB gzip against 49 KB for Vue and 38 KB for
  Svelte). The builder is not prototyped yet: risk deferred to the MVP.
- **With Vue**: identical product for the user, lighter bundle, builder on Vue Flow
  (community port), TypeScript version to pin (TS 7 / vue-tsc incompatibility observed).
- **With Svelte**: the lightest client, but an i18n library that brings in 2 moderate vulnerabilities, or
  a home-made i18n module to write and maintain.

## Evidence

- `docs/en/web/choix-techno-web.md` (weighted matrix, sensitivity, limits).
- `docs/en/web/spikes/{react,vue,svelte}/README.md`: each measurement has its reproduction command.

## Update of 2026-12-14: what was built

The decision stands and the status stays accepted.

**Built** in `web/`:

- React 19, Vite 8, TypeScript, react-i18next, in English and French (`web/src/i18n/`). A lint plugin
  refuses untranslated text in a component (`web/biome/no-untranslated-text.grit`).
- React Router, TanStack Query, React Aria Components, react-hook-form with zod, CSS Modules. The API
  client is generated from the OpenAPI contract in `packages/api-client`, which `mobile` uses too.
- `gateway` sets the session cookie `__Host-area_session`, `HttpOnly`, `Secure`, `SameSite=Lax`
  (`server/internal/gateway/httpapi/session.go`). The API is on the same origin under `/api`, so `fetch`
  sends the cookie by default: the code does not set `credentials: 'include'`. `localStorage` only holds
  the chosen language.
- The CSP is served by the web container (`web/nginx/security-headers.conf`): no inline script, and two
  style hashes for React Aria, checked by `web/src/test/csp.test.tsx`. The lint rule is Biome's
  `noDangerouslySetInnerHtml`.

**What differs from the consequences above**

- **The builder is a list of steps, not a canvas** (contract section 11), and `@xyflow/react` is not a
  dependency. A read-only graph view may come later. The builder ecosystem, a main argument of the
  comparison (weight 20 of 100), has therefore not been used.
- The choice still holds without it: removing that criterion from the matrix of
  [the comparison](../web/choix-techno-web.md) (section 5) gives React 370, Vue 360 and Svelte 310 out
  of 400. The margin over Vue is small, and comes from the code shared with `mobile`.
- **On 14 December, `main` runs no axe or end-to-end test on `web/`** (#83), although the contract
  (section 11) asks for Playwright and axe. The "0 violation" above is the result of the spike, not of the product.
