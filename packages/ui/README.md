# AREA UI (`@area/ui`)

The component library of the web clients: React 19, React Aria Components for behaviour, Tailwind
CSS v4 for style, and the values of [`@area/ui-tokens`](../ui-tokens/). The mobile client has its own
implementation under the same names, [`@area/ui-native`](../ui-native/).

## Commands

| Command | Effect |
|---|---|
| `pnpm --filter @area/ui dev` | Storybook on <http://localhost:6006>, both themes side by side |
| `pnpm --filter @area/ui check` | types, Biome and tests |
| `pnpm --filter @area/ui build` | static Storybook in `storybook-static/` |

## Use it in a client

Add `"@area/ui": "workspace:*"` to the dependencies and the Tailwind plugin of Vite
(`@tailwindcss/vite`), then import one stylesheet, once:

| Stylesheet | Contents | For |
|---|---|---|
| `@area/ui/styles.css` | theme, utilities and Tailwind's reset of the browser styles | a client written with the library, such as `web/` |
| `@area/ui/theme.css` | the same without the reset | a client with pages of its own style |

The components are designed with the reset: with `theme.css` alone, check their look before using
them on a page.

```tsx
import { Button, ThemeProvider } from '@area/ui';

<ThemeProvider>
  <Button label={t('areas.create')} onPress={create} />
</ThemeProvider>;
```

Components hold **no text of their own**: every visible or spoken string is a prop, so the client
translates it. The only default is the name of the product in `Logo`. Links and routing follow React
Aria: give the client's router to its `RouterProvider`.

## Components

One page per component, with its props, in [`docs/en/ui/components/`](../../docs/en/ui/components/)
(French: [`docs/fr/ui/components/`](../../docs/fr/ui/components/)). The exported list is
[`src/index.ts`](src/index.ts).

## Rules

- Colours, spacing, radii and text sizes come from the tokens. A Tailwind class outside them, such as
  `p-10` or `max-h-80`, produces **no CSS** and no error: look at the story.
- A component ships with its stories, its tests and its EN and FR page.
- A state is an icon and a word, never a colour alone.

## Known limits

- Contrast is not corrected and not tested: the colours are those of the design.
- The components follow the boards of the "Sirop" design and its `area3.css`, which are not in the repository.
  The builder has no drag and drop, and `OgCard` previews a share card without producing the image file.
- `Toast` uses the `UNSTABLE_Toast` API of React Aria.
- Fonts: AREA Poster (a subset of Anybody) and Inter, both under the SIL Open Font License. A client
  that serves them serves their licences too (see `web/vite.config.ts`).
