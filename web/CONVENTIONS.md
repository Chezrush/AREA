# Web conventions

Complements `doc/CODE_CONTRACT.md` (§ 4, 7, 10, 11, 13). If they disagree, the contract wins.

## Commands

| Command | Effect |
|---|---|
| `pnpm --filter web dev` | Vite dev server (API through Traefik on the same origin) |
| `pnpm --filter web check` | `tsc --noEmit` + Biome + Vitest |
| `pnpm --filter web e2e` | Playwright + axe |
| `pnpm --filter api-client gen` | regenerates the API client from `server/api/openapi.yaml` |

## Where things go

```
web/src/
  app/            router, providers (QueryClient, i18n, theme)
  features/<f>/   one folder per feature: components, hooks, routes, tests
  components/     shared accessible components (wrapping React Aria)
  i18n/           en.json, fr.json (same keys as mobile)
  styles/         design tokens (CSS variables)
```

## Rules of thumb

- Data from the server goes through TanStack Query hooks built on `packages/api-client`; no `fetch` inside components.
- Action and reaction forms are rendered from the JSON Schema in `/about.json`: no provider-specific component.
- Every interactive element is reachable and usable with the keyboard; every input has a visible label.
- Show translated error messages from the API `code`, never the raw `detail`.
- Every exported function, hook, component and type has a TSDoc comment; inside a body, a comment gives a non-obvious reason, never a paraphrase of the code (contract §§ 4 and 10).
- Styling choice (CSS Modules or Tailwind v4): to be recorded here by the web owner.
