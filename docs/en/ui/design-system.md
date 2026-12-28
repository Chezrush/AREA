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
| Design tokens, once mobile takes those of `packages/ui-tokens` (section 2) | Visible components (`<button>` on web, `<Pressable>` on Android) |
| Translation keys and texts (section 5) | Layout and navigation (React Router on web, Expo Router on mobile) |
| API client and types (`packages/api-client`, contract § 10) | Platform accessibility APIs (ARIA on web, `accessibilityLabel` on Android) |
| Component names, props and behaviour (section 3) | Styling technique (Tailwind CSS on web, `StyleSheet` on mobile: ADR 0019) |

Why not shared components (React Native Web, Tamagui): they would tie the web client to React Native
and drop React Aria Components, which the contract requires on the web (§ 11).

## 2. Design tokens

**Built** on the web: the tokens of `packages/ui-tokens`, in a light and a dark theme. `source.ts` is the only
place they are written; `pnpm --filter @area/ui-tokens gen` makes the CSS variables and the TypeScript object.
`packages/ui-tokens/src/contrast.test.ts` lists the pairs in use and fails when a text falls under 4.5:1 or a
border under 3:1, in either theme. The web follows the theme of the system; it has no theme picker yet.

**Built** on mobile: an earlier palette, in `mobile/src/theme/tokens.ts`. The tables below describe it.
**Planned**: mobile takes the tokens of `packages/ui-tokens` (#282), and these tables go away.

Names describe a **role**, never a colour, so a value can change without renaming anything.

### Colours

Palette: <https://coolors.co/fafafa-e3f2fd-db5461-686963-8aa29e>, plus two darker shades (`#C24A56`,
`#667774`) that reach the text contrast.

| Mobile | Value | Role |
|---|---|---|
| `colorBackground` | `#FAFAFA` | Page background |
| `colorSurface` | `#E3F2FD` | Header, cards, hovered or focused rows |
| `colorText` | `#686963` | Body text, on any background |
| `colorTextMuted` | `#667774` | Secondary text on background; borders |
| `colorPrimary` | `#C24A56` | Links and primary buttons |
| `colorOnPrimary` | `#FFFFFF` | Text on a primary button |
| `colorAccent` | `#DB5461` | Focus ring and borders only, never text |
| `colorDecorative` | `#8AA29E` | Decoration only, never information |

### Which colour on which background

Measured with the WCAG 2.2 formula; `mobile/src/theme/tokens.test.ts` fails if a value change breaks a required pair.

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

| Mobile | Value | Use |
|---|---|---|
| `fontSizeSm` … `fontSizeXl` | 14, 16, 20, 28 | Text sizes |
| `lineHeight` | 1.5 | Body text |
| `space1` … `space8` | 4 to 32 | Margins and padding |
| `radiusSm`, `radiusMd` | 4, 8 | Corners |
| `targetMin` | **48 dp** | Smallest touch or click target |

On the web, text sizes are in `rem`, so they follow the browser setting. On mobile the numbers are
density-independent pixels, and text sizes must scale with the system font size (`allowFontScaling`
stays on).

## 3. Components

A component has the **same name, props and behaviour** on both clients; only its rendering differs. Each
entry below says where it is built.

| Component | Props | Behaviour | Web | Mobile |
|---|---|---|---|---|
| `Layout` | none (wraps the current screen) | On web, a user has the `SideNav` of `@area/ui`: a column, a rail of icons, then bars on a phone. The current page is marked by a filled pill and `aria-current`. The account button opens a panel with the email, the language and the logout; Escape closes it and gives focus back; a failed logout closes it, and the page says why. A visitor has links to log in and register, and the language. Every page starts with a "Skip to content" link, and focus moves to the new page's `h1` after each navigation | **Built**: `web/src/components/Layout.tsx`, `AppLayout.tsx` and `AccountPanel.tsx`; `AuthPage.tsx` for the signed-out pages | **Planned** |
| `LanguageSelect` | none | Lists EN and FR, each named in itself (`English`, `Français`); the selected one has a check mark; the choice is saved and applied at once | **Built**: `web/src/components/LanguageSelect.tsx` (on `Select`) | **Planned** |
| `Select` | `label`, `value`, `onChange`, `options`, `groups`, `placeholder`, `error`, `isRequired`, `isLabelInline` | Drop-down list with a visible label. Groups have a title, and the choice is shown as `group · option`; the selected option has a check mark | **Built**: `Select` of `@area/ui` | **Planned** |
| `Checkbox` | `label`, `isSelected`, `onChange` | Box to tick with its label, for a yes or no value. Ticked: a check mark, not the colour alone | **Built**: `Checkbox` of `@area/ui` | **Planned** |
| `Switch` | `label`, `isSelected`, `onChange` | Turns something on or off. `label` says what. On: a check mark, not the colour alone; a badge beside it gives the state in words | **Built**: `Switch` of `@area/ui` | No shared component: the list screen uses the React Native `Switch` |
| `ShowMore` | `list`, `onAdded` | Adds the next page to a list, while there is one, and says why it could not. Focus moves to the first item added | **Built**: `web/src/components/ShowMore.tsx` | No shared component: the list screen has its own button |
| `TextField` | `label`, `hint` (web) or `description` (mobile), `error`, `isMultiline` (web only for now), and the usual field props (`type`, `autoComplete`, `value`…) | Visible label, help and error with the field, both read out with it. Invalid: icon, text and thicker border | **Built**: `TextField` of `@area/ui` | **Built**: `mobile/src/components/TextField.tsx` (`TextInput`; the error and the help are its accessibility hint) |
| `Button` | `label` (web) or `children` (mobile), `variant` (web only for now), `pendingLabel`, `isPending`, `onPress`, `type` | Pending: announces `pendingLabel`, ignores presses and keeps focus. On web the label stays, with a spinner; on mobile `pendingLabel` replaces it | **Built**: `Button` of `@area/ui`; with `href` it is a link | **Built**: `mobile/src/components/Button.tsx` (`Pressable`, at least 48 dp; pending also shows a spinner and is announced as busy) |
| `Alert` | `children` | Error about a whole form or page, with an icon; screen readers read it out when it appears | **Built**: `FormMessage` and `Notice` of `@area/ui` | **Built**: `mobile/src/components/Alert.tsx` (`alert` role and a polite live region) |
| `RetryAlert` | `children`, `isRetrying`, `onRetry` | `Alert` about something that could not be loaded, followed by a button to try again | **Built**: `web/src/components/RetryAlert.tsx` | **Planned** |

To add a component, add a row here in the same pull request, with its props and the states it shows
(focused, disabled, error, loading, selected).

## 4. Accessibility rules (WCAG AA)

Both clients:

- **Never colour alone**: a state also shows as text, an icon or a mark (the check mark of
  `LanguageSelect`).
- **Visible focus**: web draws a 3 px ring in the text colour with `:focus-visible`; Android keeps a
  visible focus state for keyboard and switch access.
- **Targets**: at least 44 px on web, 48 dp on Android.
- **Labels**: every control has a visible label or an accessible name (`aria-label` on web,
  `accessibilityLabel` on Android); a decorative icon is hidden from assistive technologies.
- **Text size**: web in `rem`, Android follows the system font size; layouts reflow at 200 % text.
- **Motion**: on web, every animation is under `motion-safe:`, so it stops when the system asks for less
  motion. None on mobile today; a future one checks `AccessibilityInfo.isReduceMotionEnabled()`
  on Android.

## 5. Translations

- **Same keys** on both clients, in `en.json` and `fr.json` (`web/src/i18n/`, `mobile/src/i18n/`).
- Keys follow `screen.element.state`: `workflows.title.default`, `layout.language.default`. The normal state
  is always `default`; the same key has the same text on both clients.
- Language: the saved choice, then the device or browser language, then **English**.
- No visible text outside the translation files. On web, Biome rejects text written in JSX
  (`web/biome/no-untranslated-text.grit`). The rule is meant to run on mobile too, where `<Text>` is JSX, but `biome.json` applies it to `web/src` only.

## 6. Changing a token

On the web:

1. Change the value in `packages/ui-tokens/src/source.ts`, then run `pnpm --filter @area/ui-tokens gen`.
2. Run `pnpm --filter @area/ui-tokens test`: the contrast test fails if a required pair drops below its minimum.

On mobile, until #282: change `mobile/src/theme/tokens.ts` and the tables of section 2, then run the mobile tests.
