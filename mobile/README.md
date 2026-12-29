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

## Installable APK

From the repository root, with the stack running (`make dev`):

```bash
make apk
```

The `mobile-builder` Compose service builds a release APK in Docker, with the Android SDK and no Expo account, then copies it to the `apk` volume. The web container serves it on http://localhost:8080/download/area.apk. Install it on a phone by opening that address, or with `adb install area.apk`. The first build downloads the Android SDK and takes a while; later ones reuse the Docker and Gradle caches.

The APK is signed with the debug key of the Expo template: it installs on any device, but it cannot be published on a store.

## Passkeys

The passkey module has native code, so the app needs a development build (`pnpm android`) or the APK: Expo Go cannot run it. Passkeys only work against a server with a domain, `https` and the fingerprint of the app: see [passkeys](../docs/en/mobile/passkeys.md). `AREA_PASSKEY_DOMAINS` sets the iOS associated domains at build time (`app.config.js`).

## Layout

| Path | Content |
| --- | --- |
| `app/` | Screens: each file is a route, `_layout.tsx` defines the navigation |
| `src/api/` | `createAreaApi`: the shared client from `packages/api-client` for the configured server |
| `src/features/<feature>/` | One folder per feature: its screens, logic and tests. A route in `app/` only re-exports a screen, since Expo Router treats every file there, tests included, as a route |
| `src/components/` | Shared accessible components (`Button`, `TextField`) |
| `src/theme/tokens.ts` | Design tokens shared with the web client |
| `src/i18n/` | `en.json`, `fr.json` and the i18next setup; every visible text goes through `t()` |
| `app.json` | Expo configuration (name, Android id, `area://` scheme, plugins) |
| `assets/` | Icons and splash screen |
