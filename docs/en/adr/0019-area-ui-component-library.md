# ADR 0019: AREA UI component library

- **Status**: Accepted
- **Date**: 2026-12-22 (first proposed on 2026-12-19)
- **Deciders**: the group
- **Milestone**: after the MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

Three clients draw the same product: `web` (React DOM, [ADR 0005](0005-client-web.md)), `mobile`
(Expo, [ADR 0002](0002-technologie-client-mobile.md)) and `back-office` ([ADR 0018](0018-back-office-separate-site.md)). Before this decision:

- `web/src/components/` held 12 components, 6 of them on React Aria Components. The web had 25
  `*.module.css` files (758 lines) and no Tailwind dependency.
- `mobile/src/components/` held 3 components styled with `StyleSheet`.
- Tokens existed twice by hand (`web/src/styles/tokens.css`, `mobile/src/theme/tokens.ts`).
- The design handover (`design/design-system/passation/`) describes 43 components, their screens, strings
  and tokens in the "Sirop" palette, which the code does not use. It names a React Aria and a React Native
  primitive for each component.

Code contract 1.3.0 left the web styling open and pointed to this ADR.

## Why this decision deserves an ADR

It fixes how every screen is written, adds packages to the workspace and is costly to reverse once the
components exist. It also carries the WCAG AA requirement of the subject into each component.

## Options considered

1. **Components local to each client, no shared library.** Rejected: tokens were already copied by hand,
   the back-office would be a third copy, and no catalogue showed the states of a component.
2. **An off-the-shelf library (MUI, Chakra and similar).** Rejected: its look must be overridden to match
   the handover, its accessibility depends on its release cycle, and on the web it would replace React Aria
   Components.
3. **Tamagui or React Native Web, one implementation for every client.** Rejected: the web would lose the
   semantic HTML and ARIA patterns of React Aria, and the clients share few complex screens (the builder
   exists only on the web).
4. **Components copied from a registry in the shadcn format** (the earlier proposal). Rejected: the
   library is one internal package that the clients import, so a fix is made once and no registry has to be
   kept in step. The code stays in this repository and is ours.
5. **Keep CSS Modules on the web.** No migration and no build plugin. Rejected: variants and states would be
   mapped to class names by hand in every component, and the token values are not enforced by the tool.
6. **Shared tokens and an internal web library styled with Tailwind CSS v4** (chosen).

## Decision

- **Tokens**: `packages/ui-tokens` (`@area/ui-tokens`) is the single source. It generates the CSS variables
  (light, dark, `data-theme`, `prefers-color-scheme`, reduced motion) and typed TypeScript constants.
  Clients import it; nobody copies a value.
- **Web components**: `packages/ui` (`@area/ui`), consumed with `workspace:*` and without a build step or a
  registry. Each component wraps a React Aria Components primitive where one exists, uses the names and
  props of the handover inventory, and documents where it differs.
- **Styling**: Tailwind CSS v4 with `tailwind-variants`. The stylesheet of the library removes Tailwind's
  colours, spacing, radii, text sizes, shadows, blurs and easing curves, so that only token values exist for
  them. Weights, leading, tracking and widths keep Tailwind's scales.
- **Catalogue**: Storybook in `packages/ui`, built in CI, each story shown in both themes.
- **Back-office**: it uses `packages/ui`; a component stays in the back-office until a second client needs
  it.
- **Mobile**: its own React Native implementation under the same names and props, with the shared tokens.
  The target is NativeWind, on one condition: a spike shows a NativeWind release that supports Tailwind v4
  working on Expo SDK 58. On 2026-12-22 that support is in NativeWind 5.0.0-rc.2, a release candidate; the
  stable line, 4.2, targets Tailwind 3. Until the spike, mobile keeps `StyleSheet`.

## Migration and its cost

The web moves one screen per pull request: the main path first (sign in, sign up, list of AREAs, builder,
history, services), then the rest. CSS Modules and Tailwind live side by side meanwhile. The starting point
is 25 modules and 758 lines. The duration has not been measured.

The earlier version of this ADR asked for a spike writing one component both ways before acceptance. It was
not done: the group decided without it. The first components are in pull requests #338, #393, #447 and #468.

## Consequences

- Two implementations of each component that web and mobile share; names, props and behaviour are the
  contract.
- **Not yet in place**: the contrast test of the new tokens and the axe check of the stories. The handover
  colours are unchanged, and some are under WCAG AA on light backgrounds. The existing axe checks of the web
  pages stay. Both must be done before a migrated screen is considered finished.
- The web build gains Tailwind. It emits static CSS and self-hosted fonts; the behaviour under the content
  security policy of `nginx` is to be checked when the web is wired.
- Adopting the "Sirop" palette changes the look of the web; the
  [shared UI guide](../ui/design-system.md) is updated with the first migrated screen.
- The handover says 44 px targets; Android keeps 48 dp. Later handovers are compared with the packages, not
  copied over them.

## Related ADRs

- [ADR 0002](0002-technologie-client-mobile.md): mobile client, Expo.
- [ADR 0005](0005-client-web.md): web client; its CSS Modules are replaced by this decision.
- [ADR 0018](0018-back-office-separate-site.md): back-office client.
