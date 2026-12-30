# AREA UI for mobile (`@area/ui-native`)

The React Native implementation of the component library (ADR 0019): the names and props of
[`@area/ui`](../ui/) where a web component exists, the values of
[`@area/ui-tokens`](../ui-tokens/), and `StyleSheet` for style.

## Commands

| Command | Effect |
|---|---|
| `pnpm --filter @area/ui-native dev` | Storybook in the browser (react-native-web) on <http://localhost:6007> |
| `pnpm --filter @area/ui-native check` | types, Biome and Jest |
| `pnpm --filter @area/ui-native build` | static Storybook in `storybook-static/` |

## Use it in the app

Add `"@area/ui-native": "workspace:*"` to the dependencies of the app, with what the library needs
and does not bring:

| Package | Why |
|---|---|
| `react-native-svg` (peer, 15.16.0) | liquid chains, drops, logo |
| `lucide-react-native` | the app passes its icons to the components |
| `expo-font` | loads AREA Poster, the face of the large titles |

Load the font under the name `AREAPoster-Black`, then wrap the app once:

```tsx
import { Button, ThemeProvider } from '@area/ui-native';
import { useFonts } from 'expo-font';

const [isLoaded] = useFonts({
  'AREAPoster-Black': require('@area/ui-native/fonts/AREAPoster-Black.ttf'),
});

<ThemeProvider>
  <Button label={t('areas.create')} onPress={create} />
</ThemeProvider>;
```

`ThemeProvider` follows the system for the theme and for reduced motion; `scheme` and
`isMotionReduced` force them, such as in a demonstration or a test.

In Jest, Lucide must resolve to its CommonJS build:

```json
"moduleNameMapper": {
  "^lucide-react-native$": "<rootDir>/node_modules/lucide-react-native/dist/cjs/lucide-react-native.js"
}
```

Components hold no text of their own. One page per component:
[`docs/en/ui/native/`](../../docs/en/ui/native/) (French: [`docs/fr/ui/native/`](../../docs/fr/ui/native/)).

## Known limits

- The mobile client uses the text, form and list components only (#282). The others were not run on a device
  or a simulator, and the browser Storybook does not show the Android variants.
- Widgets and live activities only draw their look: real ones need WidgetKit, ActivityKit and
  Android code.
- Contrast is tested in the mobile client only, for the pairs its screens use
  (`mobile/src/theme/theme.test.ts`). The syrups and the other pairs are not: the colours are those of the design.
- AREA Poster is a static instance of Anybody, under the SIL Open Font License (`fonts/OFL.txt`).
