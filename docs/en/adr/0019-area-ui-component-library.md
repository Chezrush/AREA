# ADR 0019: AREA UI component library

- **Status**: Proposed
- **Date**: 2026-12-19
- **Deciders**: the group, to be accepted once the web styling question below is settled
- **Milestone**: after the MVP
- **Supersedes**: -
- **Superseded by**: -

## Context

Three clients will draw the same product: `web` (React DOM, [ADR 0005](0005-client-web.md)), `mobile`
(Expo, [ADR 0002](0002-technologie-client-mobile.md)) and `back-office` ([ADR 0018](0018-back-office-separate-site.md)). Today:

- `web/src/components/` holds 12 components; 6 of them wrap React Aria Components
  (`react-aria-components` 1.23.0), which 11 files of `web/src` import. The web has 25 `*.module.css`
  files (758 lines) and no Tailwind dependency in `web/package.json`.
- `mobile/src/components/` holds 3 components (`Alert`, `Button`, `TextField`) styled with `StyleSheet`.
- Tokens exist twice by hand: `web/src/styles/tokens.css` and `mobile/src/theme/tokens.ts`, kept equal by
  two tests. `packages/` holds only `api-client`.
- The design handover (`design/design-system/passation/`) describes 43 components in `composants.json`
  (20 for web, iOS and Android; 10 web only; 5 back-office only), 246 screens in `ecrans.json`, strings in
  `i18n/`, and tokens in three forms: `tokens.css`, `tokens.ts` and a Tailwind / NativeWind theme
  (`tailwind.config.ts`). For each component it names the React Aria primitive and the React Native one.
- The handover tokens (palette "Sirop": `--mandarine`, `--ground`, `--ink`, spacing in px up to 96) do not
  match the tokens in the code (`--color-background`, `--color-primary`, spacing in rem up to 2 rem).

Code contract 1.3.0, § 11, leaves the web styling open (CSS Modules today, Tailwind v4 possible) and points
to this ADR. § 12 makes mobile follow the web: `StyleSheet` with shared tokens, or NativeWind with Tailwind.

## Why this decision deserves an ADR

It fixes how every screen of three clients is written, adds packages and a CI job, and is costly to reverse
once the 43 components exist. It also carries the WCAG AA requirement of the subject into each component.

## Options considered

1. **Keep components local to each client, no shared library** (today). Rejected for this project: tokens
   are already copied by hand and drift (the handover palette is not in the code), the back-office would be
   a third copy, and no catalogue shows a component's states for an accessibility review.
2. **An off-the-shelf library imported as a dependency** (MUI, Chakra and similar). Rejected: its look must
   be overridden to match the handover, its accessibility depends on its release cycle and not on our
   tests, and on the web it would replace React Aria Components, already adopted (§ 11).
   A fix to a component waits for an upstream release, while § 10 already requires a justification for
   each dependency.
3. **Tamagui or another universal UI framework.** Rejected: one styling engine and one component API for
   both runtimes, which drops React Aria Components on the web and adds a compiler to Vite and Expo. Four
   members, two of them owning the clients, would maintain that layer for a gain we do not need: the
   builder exists only on the web, so the clients share few complex screens.
4. **A single cross-platform implementation (React Native Web).** Rejected: the web would render React
   Native primitives and lose the semantic HTML and ARIA patterns that React Aria gives (focus management,
   keyboard on `Select`, `Switch`, dialogs) and that our axe check in CI relies on. The
   [shared UI guide](../ui/design-system.md) (§ 1) already records this choice.
5. **Shared tokens, copied components, two implementations** (chosen below).

## Decision (proposed)

- **Tokens**: one source in a versioned workspace package. It produces the CSS variables (light, dark,
  `data-theme`, `prefers-color-scheme`) and the typed TypeScript object, and the Tailwind / NativeWind theme
  if Tailwind is chosen. Clients import it; nobody copies a value. The contrast tests move with it.
- **Components**: copied from a registry in the shadcn format. The code is copied into the repository and
  owned by us, not imported from a dependency, so an accessibility fix is a pull request, not an upgrade.
- **Two implementations under the same names and props**: web on React Aria Components, mobile on React
  Native primitives, as `composants.json` lists them (`ra` and `rn` fields). Behaviour and states are the
  contract; rendering differs.
- **Storybook** for web and for React Native: one story per state listed in `composants.json` (for
  `Button`: rest, hover, press, focus, disabled, pending), in English and French.

## Open point: web styling, Tailwind v4 or CSS Modules

Settled for CSS Modules in #30 (code contract 1.2.1), reopened by the web owner on 2026-12-21. This ADR does
not decide it. Facts:

- **CSS Modules today**: 25 files, typed by `*.module.d.css.ts`, all reading `var(--…)` tokens. No migration
  cost, no build plugin. Mobile stays on `StyleSheet` (§ 12).
- **The handover offers Tailwind and plain variables**: `tailwind.config.ts` is a JavaScript config
  (`content`, `darkMode`, `theme.extend`), the shape of Tailwind v3. Tailwind v4 is configured in CSS (`@theme`); a JavaScript
  config needs the `@config` compatibility directive or a rewrite. The colours read the variables of
  `tokens.css`, so the variables are usable without Tailwind.
- **The tension**: shadcn-format components carry Tailwind classes in their TSX. With CSS Modules each
  copied component must be rewritten: classes moved to a `.module.css`, variants mapped to class names,
  dark mode written with the token variables. That is a rewrite per component, done once at copy time and
  again for each upstream update we want. With Tailwind the copy is direct, but the 25 existing modules
  are migrated, `tailwindcss` is added to the web build, and mobile moves to NativeWind (§ 12), which must
  support the chosen Tailwind version on Expo SDK 58.

Criteria for the web owner: cost of migrating the 25 modules against the cost of rewriting each copied
component; whether mobile takes NativeWind; readability of long class strings in review; CSP impact (none
expected for either, both emit static CSS, to be checked). **To become Accepted**, this ADR needs the
choice written here with its measured cost (one component copied both ways is a sufficient spike), the
code contract § 11 and § 12 amended, and the package location below agreed.

## Consequences

- **Packages (proposal)**: `packages/design-tokens/` (tokens), `packages/ui-web/` and `packages/ui-native/`
  (copied components and stories), in the existing `packages/*` workspace glob, consumed with
  `workspace:*` like `@area/api-client`. Each has a `version` and a changelog entry when it changes.
- **Back-office** (ADR 0018) uses `packages/ui-web/` as is; its five specific components
  (`AdminShell`, `ApprovalCard`…) live in the back-office until a second client needs them.
- **Storybook in CI**: the web Storybook is built and checked with axe on each pull request that touches a
  UI package; this adds a step and minutes to `CI gate`. The React Native Storybook runs on a device or
  emulator, so in CI it is limited to a build check; on-device review is manual.
- **Per component**: a story per state, the axe check (zero `serious` or `critical`, as § 11), a
  keyboard test on web, an accessibility label and a 48 dp target on Android, no text outside i18n keys.
- **Tokens drift**: `design/design-system/passation/` is a snapshot, not the source. Adopting the "Sirop"
  palette is a separate change: it re-runs the contrast tests and updates the shared UI guide. The
  handover says 44 px targets; Android keeps 48 dp. Later handovers are compared with the package, not
  copied over it.
- **Cost accepted**: two implementations of each shared component, and a registry to keep in step.

## Related ADRs

- [ADR 0002](0002-technologie-client-mobile.md): mobile client, Expo.
- [ADR 0005](0005-client-web.md): web client, React and Vite, React Aria Components.
- ADR 0018: back-office client.
