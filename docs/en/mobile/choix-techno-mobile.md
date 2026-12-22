# Mobile client technology choice: Expo vs React Native vs SwiftUI

> **AREA project, Plan milestone: technology choices**
> Decision document for the mobile client.
> Date: 2026-12-01

> **Proposed decision: Expo (React Native, TypeScript).**

---

## 1. What the mobile client must do in AREA

The subject clearly bounds the role of the mobile client, and this scope weighs on the choice:

- **Android mandatory**, iOS as a bonus.
- **View and control, not build.** The workflow builder is **web only**. The mobile client
  lists the workflows, enables or disables them, and shows what they did.
- **Full account journey**: sign-up, confirmation, local **and** OIDC login from the
  phone, subscription to Services through OAuth 2.0. If `SEC-AUTH` is selected, the login
  protections (*state*, PKCE, redirect allow-list) must be **demonstrated on mobile too**.
- **Server address configurable** by the user.
- **WCAG AA** (screen reader, touch targets, system font size) and **at least two
  languages**, from sign-up to the creation of an AREA.
- **Catalogue never hard-coded**: screens are built from the discovery endpoint
  (`about.json`) and the **OpenAPI** contract.
- **Installable APK produced by the Docker Compose stack**: the Android build must run in a
  container, with no mandatory cloud service.

The AREA mobile client is therefore an **application of forms, lists and HTTP calls**, with no
intensive graphics rendering, no local computation, and no advanced hardware access. What matters is not
raw performance, but the **speed of delivering accessible, translated screens**, the **consistency with the
API contract** and the **reproducibility of the build**.

## 2. Candidates

| | **Expo** | **React Native** | **SwiftUI** |
|---|---|---|---|
| Platforms | Android + iOS | Android + iOS | **iOS / Apple only** |
| Language | TypeScript | TypeScript | Swift |
| Engine | React Native 0.88 | React Native 0.88 | Native Apple toolkit |
| Native project | **Generated** from `app.json` (`expo prebuild`) | `android/` and `ios/` **versioned and maintained by hand** | Xcode project |
| Native modules | Expo SDK: modules versioned and tested together | Community libraries chosen and matched one by one | Apple frameworks |
| Version upgrade | Change SDK, regenerate the native code | Port the template diff by hand (Upgrade Helper) into `android/` and `ios/` | Follow Xcode |
| Accessibility | `accessibility*` properties → native views (TalkBack, VoiceOver) | Same | Native (VoiceOver) |
| i18n | `expo-localization` + tables / i18next | `react-native-localize` + tables / i18next | Xcode string catalogues |
| OpenAPI client | `openapi-typescript`, Orval…: **types shareable with a TypeScript web client** | Same | `swift-openapi-generator` |
| OIDC/OAuth login | `expo-auth-session` + `expo-web-browser` (system tab, PKCE) | `react-native-app-auth` (AppAuth) | `ASWebAuthenticationSession` |
| Dev loop | Fast Refresh, **Expo Go** on the phone without compiling | Fast Refresh, native compilation required | Xcode previews, Mac required |
| Build in Docker | Yes (`expo prebuild` + Gradle, standard Android image) | Yes (Gradle) | **No**: Xcode only exists on macOS |
| Cloud tooling | EAS Build, EAS Update, **Expo Simulators** (§ 2.1), all optional | None built in | Xcode Cloud |

**SwiftUI is eliminated outright** by two blocking constraints of the subject: it does not produce an
Android application, and its build chain does not run in Docker. We keep it in the
comparison as a **native reference**: it shows what the multiplatform abstraction costs, in size and in code,
and what the iOS app would be if the team did the bonus.

Rejected without a prototype, for this project: **Kotlin/Jetpack Compose** (native Android reference, but a
single OS and a language that is used nowhere else in the project), **Flutter** (an engine that draws
its own widgets and handles accessibility through an emulation layer, an isolated Dart language),
**Ionic/Capacitor** (the web client in a WebView brings nothing more than the web).

### 2.1 Expo Simulators: emulated phones in the cloud

On 12 November 2026 Expo launched **Expo Simulators** (also called EAS Simulator). The service starts
an **Android emulator** or an **iOS simulator** on Expo's infrastructure, which is driven from the
CLI (`npx eas-cli@latest simulator --platform android`), a REST API, a code agent, or
directly in a **browser tab** that streams the emulator's screen. A session installs
an EAS build (`--build-id`), a downloadable archive (`--application-archive-url`) or opens the
project in Expo Go, and can be started from any CI, GitHub Actions included, with Maestro or
Appium for end-to-end tests.

What this would bring to AREA:

- **Demo and defence**: the subject asks for a fallback plan for demonstrations that depend
  on third parties. A link to a browser session shows the app without a phone or a local emulator, and the
  session can be recorded.
- **Review of mobile PRs**: a web or server reviewer opens the app in their browser instead of
  installing the Android SDK, which makes cross-review realistic in a team of three.
- **End-to-end tests in CI** on a real emulator, without running one in GitHub Actions.
- **iOS without a Mac** for the side quest: a member without a Mac could test the iOS version.

## 3. State of the technologies

- **React Native** runs on its **new architecture** (JSI, Fabric rendering, TurboModules), which
  removes the old asynchronous bridge between JS and native, and uses **Hermes**, a JS engine whose code
  is compiled to *bytecode* at build time. The React Native documentation recommends starting a project
  **with a framework**, Expo first; React Native remains possible but requires maintaining the
  native projects yourself.
- **Expo** generates the native projects from the configuration (*Continuous Native Generation*):
  native changes go through versioned *config plugins* instead of hand edits
  in `android/` and `ios/`.
- **SwiftUI** is Apple's declarative UI framework, recommended for any new app on
  its platforms. It only targets the Apple ecosystem.

These statements describe documented architectures; the **figures** in this document come
only from our own measurement (section 6).

## 4. Criteria and weighting

| Criterion | Weight | Why for AREA |
|---|---|---|
| Covers Android, builds in Docker | **Eliminatory** | Required by the subject |
| Productivity on form/list screens, dev loop | High | One member carries the mobile client alone |
| Maintenance of the native project over the project's duration | High | Version upgrades, OAuth plugins, i18n, with no Android/iOS expert in the team |
| Consistency with the OpenAPI contract and the web client | High | Clients and server developed in parallel |
| Accessibility and i18n | High | Required on the whole main journey, audited |
| Security (supply chain, mobile OAuth login) | High | Required as a criterion by the subject |
| Demonstration and review | Medium | Live demo, cross-review of PRs |
| App size, start-up | Low | Control application, no distribution constraint |
| iOS | Bonus | Side quest of the subject |

start-up are not claimed here; they can be measured at the MVP milestone on the real app.
 
## 5. Decision and justification

> ### Proposed mobile technology: **Expo** (React Native, TypeScript)

1. **Covers the Android requirement**, with iOS as a bonus without a second codebase. SwiftUI is eliminated on this
   criterion alone.
2. **Less native code to maintain than React Native**: same engine, same screen code, but 0 versioned
   native files against 37. For a team without an Android or iOS specialist, this is the criterion that
   weighs most over the project's duration (version upgrades, OAuth integration, i18n).
3. **The building blocks AREA needs are in the SDK** and versioned together: OAuth/OIDC login
   (`expo-auth-session`), secure token storage (`expo-secure-store`), system language
   (`expo-localization`).
4. **TypeScript**: types generated from the OpenAPI contract can be shared with the web
   client if it is also in TypeScript (to be confirmed by the web client ADR).
5. **Dev loop and demonstration**: Expo Go to try on a phone without compiling, and
   **Expo Simulators** (§ 2.1) to show the app in a browser, have a mobile PR reviewed or
   keep a fallback demo. It is a paid service, so a convenience and not a dependency: the APK
   is still produced locally by Docker Compose.

**Accepted trade-offs**

- Dependence on Expo's release rhythm (one SDK per React Native version); we freeze the SDK
  version for the whole project unless there is a security flaw.
- npm supply chain: dependency scan in CI on the mobile lockfile.
- Expo's cloud services (EAS, Simulators) remain optional: nothing in the delivery chain
  depends on them.

## 6. References

- Expo, *Introducing Expo Simulators: cloud simulators built for agents* (12 Nov 2026):
  https://expo.dev/blog/introducing-expo-simulators-cloud-simulators-built-for-agents
- Expo Simulators documentation: https://docs.expo.dev/eas/simulators/introduction/ and
  https://docs.expo.dev/eas/simulators/how-it-works/devices-compared/
- Expo, *Continuous Native Generation* and `prebuild`: https://docs.expo.dev/workflow/continuous-native-generation/
- React Native, new architecture: https://reactnative.dev/architecture/landing-page
- React Native, getting started with or without a framework: https://reactnative.dev/docs/environment-setup
- React Native Upgrade Helper: https://react-native-community.github.io/upgrade-helper/
- SwiftUI: https://developer.apple.com/swiftui/
- **Our PoCs and the comparison script**: [`benchmark/`](benchmark/)
