# ADR 0002: Mobile client technology: Expo (React Native)

- **Status**: Accepted
- **Date**: 2026-12-01
- **Deciders**: gigabyteZ390, Chezrush, R0GW1N
- **Milestone**: Plan
- **Supersedes**: -
- **Superseded by**: -

## Context

AREA needs an **Android mobile client** (iOS as a bonus) that views and controls workflows:
list, enable/disable, run history. It does not build them, because the builder is
web only. Constraints:

- a full account journey on mobile, including **OIDC** sign-in and subscription to Services with
  **OAuth 2.0**;
- a configurable server address, the catalogue read from `about.json`, calls that follow the
  **OpenAPI** contract;
- **WCAG AA** and two languages across the main journey;
- an **installable APK produced by Docker Compose**, with no mandatory cloud service;
- a single member carries the mobile client, and the team has no Android or iOS specialist.

## Options considered

Detailed comparison and identical PoCs in [`docs/en/mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md).

| Option | For | Against (for *this* project) |
|---|---|---|
| **Expo** | Android + iOS; native project **generated** (0 native files to maintain in the PoC); SDK that covers OAuth, secure storage and language; TypeScript; Expo Go and Expo Simulators to test and demonstrate | Depends on the pace of the Expo SDKs; npm chain; paid cloud services (optional) |
| **React Native** | Same engine and same screen code as Expo, without depending on Expo | `android/` and `ios/` under version control (37 files in the PoC) to maintain and edit by hand at each integration and version upgrade |
| **SwiftUI** | Native Apple reference, shortest screen (92 lines), no dependency | **Does not produce an Android app** and cannot be built in Docker: disqualifying |

## Decision

The mobile client is written with **Expo** (React Native, TypeScript).

1. It covers Android, which is required, and iOS as a bonus with the same code.
2. With identical screen code, it removes the maintenance of the native project compared with bare
   React Native, which matters most for a team with no mobile specialist.
3. The SDK provides the building blocks AREA needs (`expo-auth-session`, `expo-secure-store`,
   `expo-localization`), versioned together.
4. Expo Go and **Expo Simulators** (emulators in the cloud, viewable in a browser) make
   testing, reviewing mobile PRs and the backup demonstration easier.

## Consequences

**Positive**

- A single language for mobile, and potentially the same as the web client (shared OpenAPI
  types), depending on the web client ADR.
- Native integrations go through configuration (`app.json`, *config plugins*), reviewable in
  a PR.

**Negative / accepted trade-offs**

- Expo SDK version frozen for the duration of the project, except for a security fix.
- npm supply chain: dependency scan in CI on the mobile lockfile. The moderate vulnerability
  known today (`minimatch`, through a build tool) is documented in the comparison.
- EAS and Expo Simulators are paid: they remain a convenience. The APK is built locally
  in Docker (`expo prebuild` + Gradle).

**Follow-up**

- At the MVP, measure the APK size and the start-up time on the real app, and check the
  build in Docker Compose.
- If evidence invalidates this choice, a new ADR replaces this one, documenting the reason and the cost.

## Evidence (reproducible)

- Comparison: [`docs/en/mobile/choix-techno-mobile.md`](../mobile/choix-techno-mobile.md)
- PoCs of the three stacks and comparison: [`docs/en/mobile/benchmark/`](../mobile/benchmark/)
  (`cd docs/en/mobile/benchmark && ./compare.sh`)
