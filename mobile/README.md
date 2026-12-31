# Mobile client

AREA's Android app, built with **Expo** (React Native, TypeScript) and **Expo Router**. It lists workflows, enables or disables them and shows what they did. It never builds workflows: the builder is web only.

Conventions: [`CONVENTIONS.md`](CONVENTIONS.md). Code rules: [`docs/en/CODE_CONTRACT.md`](../docs/en/CODE_CONTRACT.md).

## Prerequisites

- Node and **pnpm** at the versions pinned in `.mise.toml` (`mise install` at the repository root)
- **Java 17**, with `JAVA_HOME` set
- **Android SDK** with an emulator: `ANDROID_HOME` set, `emulator` and `adb` on the `PATH`

## Commands

Dependencies are installed once from the repository root (`pnpm install`): the workspace and the lockfile are shared. The other commands run from `mobile/`:

| Command | Effect |
| --- | --- |
| `emulator -list-avds` | Lists the available emulators |
| `emulator -avd <name> &` | Starts an emulator |
| `pnpm android` | Builds the app, installs it on the emulator and starts Metro |
| `pnpm start` | Starts Metro only, when the app is already installed |
| `pnpm check` | Everything the CI runs on the mobile client: `typecheck`, `lint`, `test` |
| `pnpm typecheck` | Type checks with `tsc` |
| `pnpm lint` | Lints and checks formatting with Biome |
| `pnpm format` | Fixes formatting and safe lint findings |
| `pnpm test` | Runs the Jest tests |
| `npx expo-doctor` | Checks the dependencies and the Expo configuration |
| `npx expo install <package>` | Adds a package at a version compatible with the SDK |

After adding a package with native code, run `pnpm android` again to rebuild. The `android/` folder is generated: never edit or commit it; native configuration goes through `app.json`.

## On an iPhone

iOS is for development only: the project delivers an Android APK. It needs a Mac with Xcode, CocoaPods and an Apple ID added in Xcode (*Settings → Accounts*); a free one is enough, and the app then has to be installed again after 7 days.

Plug the iPhone in, trust the Mac, turn on *Settings → Privacy & Security → Developer Mode*, then from `mobile/`:

```bash
npx expo run:ios --device --configuration Release
```

The app then runs without Metro. For the simulator, run `pnpm ios`. The `ios/` folder is generated, like `android/`. A server outside the local network must be in `https://`: iOS refuses plain `http://` there. Expo Go does not open the app: the passkey module has native code.

## Installable APK

From the repository root, with the stack running (`make dev`):

```bash
make apk
```

The `mobile-builder` Compose service builds a release APK in Docker, with the Android SDK and no Expo account, then copies it to the `apk` volume. The web container serves it on http://localhost:8080/download/area.apk. Install it on a phone by opening that address, or with `adb install area.apk`. The first build downloads the Android SDK and takes a while; later ones reuse the Docker and Gradle caches.

Set `EXPO_PUBLIC_SERVER_ADDRESS` (see `.env.example`) to propose a server address at first launch: the app checks it by itself. It can still be changed.

The APK is signed with the debug key of the Expo template: it installs on any device, but it cannot be published on a store.

## Passkeys

The passkey module has native code, so the app needs a development build (`pnpm android`) or the APK: Expo Go cannot run it. Passkeys only work against a server with a domain, `https` and the fingerprint of the app: see [passkeys](../docs/en/mobile/passkeys.md). `AREA_PASSKEY_DOMAINS` sets the iOS associated domains at build time (`app.config.js`).

## Layout

| Path | Content |
| --- | --- |
| `app/` | Screens: each file is a route, `_layout.tsx` defines the navigation |
| `src/api/` | `createAreaApi`: the shared client from `packages/api-client` for the configured server |
| `src/features/<feature>/` | One folder per feature: its screens, logic and tests. A route in `app/` only re-exports a screen, since Expo Router treats every file there, tests included, as a route |
| `src/components/` | What the screens share and the library does not have: `Screen`, `Loading`, `LoadError`. The other components come from [`@area/ui-native`](../packages/ui-native/), the tokens from `@area/ui-tokens` |
| `src/theme/` | The chosen theme (system, light or dark), saved on the phone; `theme.test.ts` checks the contrasts |
| `src/i18n/` | `en.json`, `fr.json`, the i18next setup and the chosen language, saved on the phone; every visible text goes through `t()` |
| `app.json` | Expo configuration (name, Android id, `area://` scheme, plugins) |
| `assets/` | Icons and the word of the launch screen, drawn from `app-icon.svg` and `logo.svg` of `design/design-system/passation/`. The two Android icons keep the drawing inside the central circle (66 of 108 dp), since each phone cuts its own shape |
| `src/features/launch/` | The opening: 2.8 s at first launch, 0.9 s later, the still word when motion is reduced. It follows the launch screen of the system, set in `app.json`. iOS keeps the memory of the first launch when the app is deleted |
