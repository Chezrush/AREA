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
| Design tokens, in `packages/ui-tokens` (section 2) | Visible components (`<button>` on web, `<Pressable>` on Android) |
| Translation keys and texts (section 5) | Layout and navigation (React Router on web, Expo Router on mobile) |
| API client and types (`packages/api-client`, contract § 10) | Platform accessibility APIs (ARIA on web, `accessibilityLabel` on Android) |
| Component names, props and behaviour (section 3) | Styling technique (Tailwind CSS on web, `StyleSheet` on mobile: ADR 0019) |

Why not shared components (React Native Web, Tamagui): they would tie the web client to React Native
and drop React Aria Components, which the contract requires on the web (§ 11).

## 2. Design tokens

**Built** on both clients: the tokens of `packages/ui-tokens`, in a light and a dark theme. `source.ts` is the only
place they are written; `pnpm --filter @area/ui-tokens gen` makes the CSS variables and the TypeScript object.
`packages/ui-tokens/src/contrast.test.ts` lists the pairs in use and fails when a text falls under 4.5:1 or a
border under 3:1, in either theme.

- On the web, `@area/ui` uses them. The web follows the theme of the system; it has no theme picker yet.
- On mobile, `@area/ui-native` uses them, and `mobile/src/theme/theme.test.ts` checks the texts of the screens again.

Names describe a **role**, never a colour, so a value can change without renaming anything.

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
| `Select` | `label`, `value`, `onChange`, `options`, `placeholder`, `error`, and `groups`, `isRequired`, `isLabelInline` (web only) | Drop-down list with a visible label. Groups have a title, and the choice is shown as `group · option`; the selected option has a check mark | **Built**: `Select` of `@area/ui` | In `@area/ui-native`, not used by the app yet |
| `Checkbox` | `label`, `isSelected`, `onChange` | Box to tick with its label, for a yes or no value. Ticked: a check mark, not the colour alone | **Built**: `Checkbox` of `@area/ui` | In `@area/ui-native`, not used by the app yet |
| `Switch` | `label`, `isSelected`, `onChange` | Turns something on or off. `label` says what. On: a check mark, not the colour alone; a badge beside it gives the state in words | **Built**: `Switch` of `@area/ui` | **Built**: `Switch` of `@area/ui-native` |
| `ShowMore` | `list`, `onAdded` | Adds the next page to a list, while there is one, and says why it could not. Focus moves to the first item added | **Built**: `web/src/components/ShowMore.tsx` | No shared component: the list screen has its own button |
| `TextField` | `label`, `hint`, `error`, `isMultiline`, and the usual field props (`type`, `autoComplete`, `value`…) | Visible label, help and error with the field, both read out with it. Invalid: icon, text and thicker border | **Built**: `TextField` of `@area/ui` | **Built**: `TextField` of `@area/ui-native` (the error, or else the help, is its accessibility hint) |
| `Button` | `label`, `variant`, `pendingLabel`, `isPending`, `onPress`, `type` | Pending: announces `pendingLabel`, ignores presses and keeps focus. The label stays, with a spinner | **Built**: `Button` of `@area/ui`; with `href` it is a link | **Built**: `Button` of `@area/ui-native` |
| `Alert` | `children` | Error about a whole form or page, with an icon; screen readers read it out when it appears | **Built**: `FormMessage` and `Notice` of `@area/ui` | **Built**: `FormMessage` of `@area/ui-native` (`alert` role and an assertive live region) |
| `RetryAlert` | `children`, `isRetrying`, `onRetry` | `Alert` about something that could not be loaded, followed by a button to try again | **Built**: `web/src/components/RetryAlert.tsx` | **Built**: `LoadError` in `mobile/src/components/QueryStates.tsx` |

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
- **Motion**: every animation stops when the system asks for less motion. On web it is under `motion-safe:`; on
  mobile the components of `@area/ui-native` (switch, spinner, field in error) check it, and any new animation
  checks `AccessibilityInfo.isReduceMotionEnabled()`.

## 5. Translations

- **Same keys** on both clients, in `en.json` and `fr.json` (`web/src/i18n/`, `mobile/src/i18n/`).
- Keys follow `screen.element.state`: `workflows.title.default`, `layout.language.default`. The normal state
  is always `default`; the same key has the same text on both clients.
- Language: the saved choice, then the device or browser language, then **English**.
- No visible text outside the translation files. On web, Biome rejects text written in JSX
  (`web/biome/no-untranslated-text.grit`). The rule is meant to run on mobile too, where `<Text>` is JSX, but `biome.json` applies it to `web/src` only.

## 6. Changing a token

1. Change the value in `packages/ui-tokens/src/source.ts`, then run `pnpm --filter @area/ui-tokens gen`.
2. Run `pnpm --filter @area/ui-tokens test` and `pnpm --filter mobile test`: the contrast tests fail if a required
   pair drops below its minimum.
