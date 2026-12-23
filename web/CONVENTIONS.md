# Web conventions

Complements `docs/en/CODE_CONTRACT.md` (§ 4, 7, 10, 11, 13). If they disagree, the contract wins.

## Commands

| Command | Effect |
|---|---|
| `pnpm --filter web dev` | Vite dev server (API through Traefik on the same origin) |
| `pnpm --filter web check` | `tsc --noEmit` + Biome + Vitest |
| `pnpm --filter web format` | applies Biome formatting and safe fixes |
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
- Styling: **Tailwind CSS v4** through `@area/ui` (ADR 0019). A screen not migrated yet keeps its **CSS Module**: the styles sit next to the component in `Component.module.css`, with `Component.module.d.css.ts` listing its classes, so a wrong class name fails to compile.
- `@area/ui` (component library) is installed; only its `theme.css` is loaded, and no page uses its components yet. `index.html` pins `data-theme="light"` until the pages use its tokens.
- Colours, text sizes, spacing and radii come from the tokens in `styles/tokens.css`; never a raw colour for text, background or border. Which colour may go on which background: `docs/en/ui/design-system.md`, shared with mobile.
