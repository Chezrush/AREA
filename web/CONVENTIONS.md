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
  components/     frame of the pages and what features share, on @area/ui
  i18n/           en.json, fr.json (same keys as mobile)
  site/           public pages, rendered to HTML by the build, with their own texts (ADR 0030)
  styles/         the few global rules
```

## Rules of thumb

- Data from the server goes through TanStack Query hooks built on `packages/api-client`; no `fetch` inside components.
- Action and reaction forms are rendered from the JSON Schema in `/about.json`: no provider-specific component.
- Every interactive element is reachable and usable with the keyboard; every input has a visible label.
- Show translated error messages from the API `code`, never the raw `detail`.
- Every exported function, hook, component and type has a TSDoc comment; inside a body, a comment gives a non-obvious reason, never a paraphrase of the code (contract §§ 4 and 10).
- Styling: **Tailwind CSS v4** through `@area/ui` (ADR 0019). `styles/index.css` loads `@area/ui/styles.css`; no CSS Module, and `styles/global.css` holds only what a class cannot say. `site/site.css` does the same for the scenes of the public pages.
- A component of `@area/ui` comes before a new one: see [its pages](../docs/en/ui/components/). `src/components/` holds only what needs the texts, the session or the routes of this client.
- The library has no text: every string is a prop, from the translation files. Icons are `lucide-react` components, also props.
- Links and buttons with an `href` go through the router: `Layout` gives React Aria the navigation of React Router.
- Colours, text sizes, spacing and radii come from the tokens of `packages/ui-tokens`, as Tailwind classes. A class outside the tokens (such as `p-10`) gives no style and no error: use a token, or an explicit `[...]` value.
- A public page (`src/site/`) is static HTML: links only, no hook, no `onPress`. Two scripts only: `theme.ts` sets the theme before the page is drawn, `smooth.ts` guides the wheel after it, and the page is whole without them. Its texts are in `src/site/{en,fr}.json`, and it is added to `pages` in `render.tsx`.
- Both themes are supported and follow the system: check a new screen in light and in dark.
