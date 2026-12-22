# Web front-end spike: Next.js 16 (App Router, SSR + BFF)

Exploratory, throwaway code. Same target as the neighbouring React/Vue/Svelte spikes, but with server-side rendering and a BFF (Node route handlers) between the browser and the Go server (here the mock `../mock-server/server.mjs`).

## Versions (checked on 2026-12-01)

next 16.4.6 (`npm view next version`), react/react-dom 19.3.1, typescript 7.0.2, @types/react 19.3.3, @types/react-dom 19.3.0, @types/node (latest). Node v26.13.0, npm 11.20.0, macOS. i18n: **simple dictionary** (`app/lib/i18n.ts`, language in a `lang` cookie read on the server side), no next-intl, to limit dependencies.

## Commands

```sh
PORT=8084 node docs/en/web/spikes/mock-server/server.mjs      # from the root
cd docs/en/web/spikes/nextjs && npm install && npm run build
AREA_API_URL=http://localhost:8084 npm start               # next start -p 4177
```

`AREA_API_URL` is a **server** variable (read at run time by the BFF, never sent to the browser).

## Measurements

| Measurement | Result | Command |
|---|---|---|
| Packages | 30 | `npm ls --all --parseable \| wc -l` |
| Vulnerabilities | 0 (all) / 0 (`--omit=dev`) | `npm audit`, `npm audit --omit=dev` |
| Build time | 3.98 s real (**1 run only**, `.next` cache absent) | `/usr/bin/time -p npm run build` |
| Client JS | 572,131 B raw, 175,897 B gzip (file-by-file sum) | `find .next/static -name '*.js'` + `wc -c` / `gzip -c` |
| `next start` memory | 110,528 KB RSS idle, 131,088 KB after 1 login + 1 SSR render | `ps -o rss= -p <pid>` |
| `sid` cookie relayed | yes, httpOnly; `localStorage` empty | curl + `react/a11y/check.mjs` |
| SSR list | served HTML contains `<h3>github</h3>`, `<h3>timer</h3>` | `curl -b cookies localhost:4177/services` |
| axe (WCAG 2.x A/AA) | 1 *serious* violation `document-title` on every screen (no `metadata.title` set, not fixed for lack of time) | `BASE_URL=http://localhost:4177 node check.mjs` in `../react/a11y` |
| XSS | text escaped, 0 `<img>` injected, no alert | same |

Inconclusive / not measured: the script read `aria-describedby = null` after the login error although the component sets it (not investigated, possibly read before the re-render); the i18n check read the `h2` in French right after the language change, because the change goes through `router.refresh()` (server round trip) and the script does not wait: the switch is therefore **not proven** by this script. CSP not measured. Only one build run.

## Client/server boundary

- **What the BFF does** (`app/api/login/route.ts`, `app/services/page.tsx`): relay the login request to the Go server and copy its httpOnly `Set-Cookie`; for the list page, forward the `sid` cookie to `GET /me`, then read `/about.json` and render the HTML. Proxy and session only.
- **What it must not do**: validate workflows, call third-party Services, store OAuth tokens, decide on a right. All business rules stay in the Go server, the single source of truth; otherwise validation is duplicated and the boundary blurs.
- **Docker Compose**: one more Node container to run (≈110-130 MB RSS measured here), with its life cycle, its logs and its security updates, instead of static files served by a lightweight web server or by the Go server.
- **Subject**: it explicitly discourages full-stack frameworks that blur the boundary between presentation and business logic ("No full-stack framework", CLAUDE.md, architecture principles). Next.js with a BFF is precisely this kind of tool: usable only with strict discipline, to be justified in the ADR. The OpenAPI contract would then also have to cover or explicitly exclude the BFF routes.
