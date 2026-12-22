# ADR 0023: Mobile client: alternatives rejected, and widgets and live surfaces

- **Status**: Proposed
- **Date**: 2026-12-21
- **Deciders**: the group
- **Milestone**: Final Product
- **Supersedes**: -
- **Superseded by**: -

It completes [ADR 0002](0002-technologie-client-mobile.md) (Expo) without replacing it: Expo stays.

## Context

[ADR 0002](0002-technologie-client-mobile.md) and [`choix-techno-mobile.md`](../mobile/choix-techno-mobile.md)
compared three stacks with the same proof of concept ([`benchmark/`](../mobile/benchmark/), `results.txt`):
Expo, React Native without Expo and SwiftUI. Kotlin with Jetpack Compose, Flutter and Ionic/Capacitor were
rejected **without a prototype**, on stated reasons only. Kotlin Multiplatform is not mentioned anywhere.

The design handover adds surfaces outside the app: home-screen widgets for iOS and Android (toggle, latest
runs, summary of the day, service to reconnect), iOS Live Activities and Android Live Updates that follow a run
in progress (`design/apps/README.md`, sections 11 to 14). Its product rule
([`passation/README.md`](../../../design/design-system/passation/README.md)): the mobile follows and drives,
the web builds; no builder and no review approval on mobile, widgets and live activities included.

What the repository holds today:

- Code contract § 12 ([`CODE_CONTRACT.md`](../CODE_CONTRACT.md)) names `expo-notifications` and `expo-widgets`,
  and allows native code only in `mobile/modules/<name>` (Expo Modules API, Kotlin and Swift), with a
  justification in the pull request. [`mobile/CONVENTIONS.md`](../../../mobile/CONVENTIONS.md) says "Android
  first; iOS-specific extras (widgets, Live Activities, App Intents) only after the MVP".
- [`mobile/package.json`](../../../mobile/package.json) depends on neither `expo-notifications` nor
  `expo-widgets`, and `mobile/modules/` does not exist. The lockfile lists `expo-widgets` only as an optional
  peer of `babel-preset-expo` 58.0.30, whose `widgets-plugin.js` turns functions marked with a `'widget'`
  directive into strings. Which platforms `expo-widgets` covers, and whether it can draw a Live Activity or an
  Android Live Update, is **to be verified**: the package is not installed.
- [`openapi.yaml`](../../../server/api/openapi.yaml) gives what a widget can read: `listRuns`, `getRun` (run
  `status` among `queued`, `running`, `retrying`, `suspended`, `succeeded`, `failed`, `rejected`, `expired`),
  `listWorkflows`, `setWorkflowEnabled` and connection `status` (`connected`, `needs_reauth`). There is **no**
  push token registration, no notification sending and no event stream on the server.
- The APK is built in Docker by `mobile-builder` ([`mobile/Dockerfile`](../../../mobile/Dockerfile)):
  `expo prebuild --platform android`, then Gradle. Nothing builds iOS, which needs Xcode on macOS.

## Why this decision deserves an ADR

A widget or a live surface is native code on each platform, outside the React Native tree. It changes the
build, the server contract (push) and the accessibility audit, and it reopens the question of the stack:
if most new screens were native, Expo would lose its main argument.

## Options considered

**Stack (rejected for this project, Expo stays)**

| Option | Evidence | Why not here |
|---|---|---|
| Flutter | None measured; one line in `choix-techno-mobile.md` | Dart is used nowhere else, so no type shared with the web client ([ADR 0005](0005-client-web.md)) through `packages/api-client`; the comparison notes that it draws its own widgets and reaches accessibility through an emulation layer |
| Kotlin Multiplatform | None, not mentioned before | Kotlin is used nowhere else in the repository; a new language and toolchain for one mobile owner with no native specialist; API types generated a second time from OpenAPI |
| Native Swift and Kotlin apps | SwiftUI measured (92 lines, no Android, no Docker build); Kotlin rejected unmeasured | Two apps, two i18n catalogues and two audits for one member; the iOS app cannot be built in Docker |

These rejections rest on stated reasons, not on measurement, except SwiftUI. Measuring them would mean
rebuilding the same screen as the benchmark and adding one widget, then comparing lines, native files to
maintain, Docker build and TalkBack result.

**Widgets and live surfaces**

| Option | For | Against |
|---|---|---|
| A. Library first (`expo-widgets`, `expo-notifications`), native module in `mobile/modules/<name>` where it falls short | Stays inside Expo and the code contract; native code is limited and reviewed | Platform coverage unverified; Swift and Kotlin to learn for the parts not covered |
| B. Native modules in Kotlin and Swift for every surface | Full access to each platform | Most code, no shared component, two reviews per change |
| C. No widgets and no live surfaces | Nothing to build or audit | The design surfaces are dropped; the app must be opened to follow a run |

## Decision

1. Expo remains the mobile stack (ADR 0002). Flutter, Kotlin Multiplatform and native apps are rejected.
2. The mobile client gets home-screen widgets, iOS Live Activities and Android Live Updates, through option A.
3. Every surface follows the handover rule: it shows and toggles, it never builds a workflow and never
   approves a review. A `suspended` run opens the app, which sends the user to the web.
4. No secret on the home screen or the lock screen: no token, no email, no step content; a widget shows
   names, statuses and times, and the session token stays in `expo-secure-store`.
5. This ADR becomes Accepted once a spike per platform shows: one widget built and running, one live surface
   updated during a run, the Android part built by `mobile-builder`, and TalkBack and VoiceOver reading it.

## Consequences

**Positive**: the design surfaces have a defined path; native code stays confined to `mobile/modules/`;
the stack question is answered in writing for the defence.

**Negative and accepted costs**

- The server must add push token registration and notification sending, described in OpenAPI in the same pull
  request. Without push, a live surface updates only while the app runs; how often is to be measured.
- iOS widgets and Live Activities cannot come from the Docker build: they need a Mac, which only makes the iOS
  bonus harder. Whether Gradle in `mobile-builder` compiles an Android widget module unchanged is unverified.
- Native modules require a development build instead of Expo Go (`mobile/CONVENTIONS.md`).
- WCAG AA extends to each widget: accessible labels, contrast, system font size.

**Next**: install and read `expo-widgets` and `expo-notifications` for SDK 58; run the two spikes; write the
push endpoints; update `mobile/CONVENTIONS.md`, which still defers these surfaces.

## Related ADRs

- [ADR 0002](0002-technologie-client-mobile.md): mobile client technology, Expo (completed here).
- [ADR 0005](0005-client-web.md): web client, React + Vite, whose TypeScript types the mobile shares.
