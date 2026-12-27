# Shared UI guide: web and mobile

- **Status**: Proposed, to be reviewed by the owners of both clients
- **Date**: 2026-12-11
- **Scope**: the web client (`web/`) and the Android client (`mobile/`)

Each statement is marked **Built** (in the repository, can be shown) or **Planned** (decided, not yet
written). The code contract (`docs/en/CODE_CONTRACT.md`) wins over this guide if they disagree.

## 1. What is shared, what is not

Both clients must look and behave like one product, but React DOM and React Native do not render the
same elements. So the clients share everything except the rendering code.

| Shared between web and mobile | Written once per platform |
|---|---|
| Design tokens: same names, same values (section 2) | Visible components (`<button>` on web, `<Pressable>` on Android) |
| Translation keys and texts (section 5) | Layout and navigation (React Router on web, Expo Router on mobile) |
| API client and types (`packages/api-client`, contract § 10) | Platform accessibility APIs (ARIA on web, `accessibilityLabel` on Android) |
| Component names, props and behaviour (section 3) | Styling technique (Tailwind CSS on web, `StyleSheet` on mobile: ADR 0019) |

Why not shared components (React Native Web, Tamagui): they would tie the web client to React Native
and drop React Aria Components, which the contract requires on the web (§ 11).

## 2. Design tokens

**Built** on the web: `web/src/styles/tokens.css`, checked by `web/src/styles/tokens.test.ts`.
**Built** on mobile: the tokens of `packages/ui-tokens`, in a light and a dark theme, through `@area/ui-native`.
`mobile/src/theme/theme.test.ts` fails when a text falls under 4.5:1 on its ground. The tables below describe the web tokens only.

Names describe a **role**, never a colour, so a value can change without renaming anything.

### Colours

Palette: <https://coolors.co/fafafa-e3f2fd-db5461-686963-8aa29e>, plus two darker shades (`#C24A56`,
`#667774`) that reach the text contrast.

| Web (CSS variable) | Mobile | Value | Role |
|---|---|---|---|
| `--color-background` | `colorBackground` | `#FAFAFA` | Page background |
| `--color-surface` | `colorSurface` | `#E3F2FD` | Header, cards, hovered or focused rows |
| `--color-text` | `colorText` | `#686963` | Body text, on any background |
| `--color-text-muted` | `colorTextMuted` | `#667774` | Secondary text on background; borders |
| `--color-primary` | `colorPrimary` | `#C24A56` | Links and primary buttons |
| `--color-on-primary` | `colorOnPrimary` | `#FFFFFF` | Text on a primary button |
| `--color-accent` | `colorAccent` | `#DB5461` | Focus ring and borders only, never text |
| `--color-decorative` | `colorDecorative` | `#8AA29E` | Decoration only, never information |

### Which colour on which background

Measured with the WCAG 2.2 formula; `tokens.test.ts` fails if a value change breaks a required pair.

| Foreground | On | Ratio | Allowed for |
|---|---|---|---|
| text | background | 5.31:1 | text |
| text | surface | 4.85:1 | text |
| text-muted | background | 4.52:1 | text |
| text-muted | surface | 4.13:1 | borders only (below 4.5:1) |
| primary | background | 4.56:1 | text |
| primary | surface | 4.17:1 | borders only (below 4.5:1) |
| on-primary | primary | 4.76:1 | text |
| accent | background | 3.69:1 | focus ring, borders (at least 3:1) |
| accent | surface | 3.37:1 | focus ring, borders (at least 3:1) |
| decorative | background | 2.60:1 | nothing that carries information |

### Other tokens

| Web | Mobile | Value | Use |
|---|---|---|---|
| `--font-size-sm` … `--font-size-xl` | `fontSizeSm` … `fontSizeXl` | 0.875, 1, 1.25, 1.75 rem (14, 16, 20, 28) | Text sizes |
| `--line-height` | `lineHeight` | 1.5 | Body text |
| `--space-1` … `--space-8` | `space1` … `space8` | 0.25 to 2 rem (4 to 32) | Margins and padding |
| `--radius-sm`, `--radius-md` | `radiusSm`, `radiusMd` | 0.25, 0.5 rem (4, 8) | Corners |
| `--target-min` | `targetMin` | 2.75 rem (44 px) on web; **48 dp** on Android | Smallest touch or click target |

On the web, sizes are in `rem` so text follows the browser setting. On mobile the numbers are
density-independent pixels, and text sizes must scale with the system font size (`allowFontScaling`
stays on).

## 3. Components

A component has the **same name, props and behaviour** on both clients; only its rendering differs. Each
entry below says where it is built.

| Component | Props | Behaviour | Web | Mobile |
|---|---|---|---|---|
| `Layout` | none (wraps the current screen) | Header with the product name and the links of the main pages, the current one marked by a line and bold text, then the language picker for a visitor or `AccountMenu` for a user. On web, the header stays at the top, starts with a "Skip to content" link, and focus moves to the new page's `h1` after each navigation | **Built**: `web/src/components/Layout.tsx` | **Planned** |
| `LanguageSelect` | none | Lists EN and FR, each named in itself (`English`, `Français`); the selected one has a check mark; the choice is saved and applied at once | **Built**: `web/src/components/LanguageSelect.tsx` (on `Select`) | **Planned** |
| `AccountMenu` | `email`, `logout` | "Account" button that opens a panel with the email, the language and the logout button. Escape closes it and gives focus back to the button. A failed logout closes it, and the page says why | **Built**: `web/src/components/AccountMenu.tsx` | No shared component yet |
| `Select` | `label`, `value`, `onChange`, `options` or `groups`, `placeholder`, `error`, `isRequired`, `canBeEmpty` (adds a "no value" choice), `isInline` (label beside the list) | Drop-down list with a visible label. Groups have a title, and the choice is shown as `group · option`; the selected option has a check mark | **Built**: `web/src/components/Select.tsx` (React Aria `Select`) | In `@area/ui-native`, not used by the app yet |
| `Checkbox` | `children`, `isSelected`, `onChange` | Box to tick with its label, for a yes or no value. Ticked: a check mark, not the colour alone | **Built**: `web/src/components/Checkbox.tsx` (React Aria `Checkbox`) | In `@area/ui-native`, not used by the app yet |
| `Switch` | `label`, `children`, `isSelected`, `isPending`, `onChange` | Turns something on or off. `label` says what, `children` gives the state in text, so the state is never colour alone. While pending it ignores presses and keeps focus | **Built**: `web/src/components/Switch.tsx` (React Aria `Switch`) | **Built**: `Switch` of `@area/ui-native` |
| `ButtonLink` | `to`, `children` | Link to the main action of a page, drawn as a primary button | **Built**: `web/src/components/ButtonLink.tsx` | **Planned** |
| `ShowMore` | `list`, `onAdded` | Adds the next page to a list, while there is one, and says why it could not. Focus moves to the first item added | **Built**: `web/src/components/ShowMore.tsx` | No shared component: the list screen has its own button |
| `TextField` | `label`, `description`, `error`, `isMultiline` (web only for now), and the usual field props (`type`, `autoComplete`, `value`…) | Visible label, help above the input, error below it. The help and the error are read out with the field. Invalid: icon, text and thicker border | **Built**: `web/src/components/TextField.tsx` (React Aria `TextField`) | **Built**: `TextField` of `@area/ui-native` (`hint` instead of `description`; the error, or else the help, is its accessibility hint) |
| `Button` | `children`, `variant`, `pendingLabel`, `isPending`, `onPress`, `type` | `primary` (default) or `secondary`, for an action that matters less. Pending: shows `pendingLabel`, ignores presses and keeps focus | **Built**: `web/src/components/Button.tsx` (React Aria `Button`) | **Built**: `Button` of `@area/ui-native` (`label` instead of `children`; pending shows a spinner next to the label and announces `pendingLabel`) |
| `Alert` | `children` | Error about a whole form or page, with an icon; screen readers read it out when it appears | **Built**: `web/src/components/Alert.tsx` | **Built**: `FormMessage` of `@area/ui-native` (`alert` role and an assertive live region) |
| `RetryAlert` | `children`, `isRetrying`, `onRetry` | `Alert` about something that could not be loaded, followed by a button to try again | **Built**: `web/src/components/RetryAlert.tsx` | **Built**: `LoadError` in `mobile/src/components/QueryStates.tsx` |

To add a component, add a row here in the same pull request, with its props and the states it shows
(focused, disabled, error, loading, selected).

## 4. Accessibility rules (WCAG AA)

Both clients:

- **Never colour alone**: a state also shows as text, an icon or a mark (the check mark of
  `LanguageSelect`).
- **Visible focus**: web uses `--color-accent` as a 3 px ring with `:focus-visible`; Android keeps a
  visible focus state for keyboard and switch access.
- **Targets**: at least 44 px on web, 48 dp on Android.
- **Labels**: every control has a visible label or an accessible name (`aria-label` on web,
  `accessibilityLabel` on Android); a decorative icon is hidden from assistive technologies.
- **Text size**: web in `rem`, Android follows the system font size; layouts reflow at 200 % text.
- **Motion**: none on web today; on mobile, the components of `@area/ui-native` move (switch, spinner, field in
  error) and stop when the system asks for less motion. Any future animation is written inside
  `@media (prefers-reduced-motion: no-preference)` on web and checks `AccessibilityInfo.isReduceMotionEnabled()`
  on Android.

## 5. Translations

- **Same keys** on both clients, in `en.json` and `fr.json` (`web/src/i18n/`, `mobile/src/i18n/`).
- Keys follow `screen.element.state`: `workflows.title.default`, `layout.language.default`. The normal state
  is always `default`; the same key has the same text on both clients.
- Language: the saved choice, then the device or browser language, then **English**.
- No visible text outside the translation files. On web, Biome rejects text written in JSX
  (`web/biome/no-untranslated-text.grit`). The rule is meant to run on mobile too, where `<Text>` is JSX, but `biome.json` applies it to `web/src` only.

## 6. Changing a token

1. On the web, change the value in `web/src/styles/tokens.css`. For mobile, change `packages/ui-tokens/src/source.ts`, then run
   `pnpm --filter @area/ui-tokens gen` and `pnpm --filter mobile test`.
2. Run `pnpm --filter web test`: the contrast test fails if a required pair drops below its minimum.
3. Update the tables of section 2.
