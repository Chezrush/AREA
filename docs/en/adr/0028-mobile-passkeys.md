# ADR 0028: Passkeys in the mobile app

- **Status**: Proposed
- **Date**: 2026-12-29
- **Deciders**: Chezrush; the group still has to confirm
- **Milestone**: Final Product (implemented in code; not yet tried on a device, #513)
- **Supersedes**: the part of [0027](0027-identity-library.md) that left mobile passkeys for later
- **Superseded by**: -

## Context

[ADR 0027](0027-identity-library.md) added passkeys as a second step and left Android origins "set when
mobile passkeys are built". The web client had them; the mobile app told its user to sign in on the web.
An account that only has a passkey could not use the phone app without a recovery code.

Expo has no passkey API. A passkey is bound to a domain: Android (Credential Manager) and iOS
(AuthenticationServices) only let an app use the passkeys of a domain that names the app.

## Options

| Module | For | Against, for this project |
|---|---|---|
| A. [`react-native-passkey`](https://github.com/f-23/react-native-passkey) (chosen) | Takes and returns the JSON of WebAuthn, what the server already speaks; one code per failure; cancellation; MIT; released in December 2026 | A React Native module of the former bridge, run through the interop layer; one maintainer |
| B. [`react-native-passkeys`](https://github.com/peterferguson/react-native-passkeys) | An Expo module, close to `navigator.credentials` | 0.4, its errors are not documented |
| C. A module of our own in `mobile/modules/` ([ADR 0023](0023-mobile-platform-capabilities.md)) | No dependency | Kotlin and Swift on two security APIs to write and keep, with no Mac to test Swift |

**Decision: A.** The library is behind one file, `mobile/src/features/auth/passkey.ts`, so changing it
touches nothing else.

## Decisions

- **The app checks the domain itself.** A browser refuses a request for another domain than that of the
  page. An app has no such guard, and here the user types the server address: a hostile server could
  relay the request of the real one, and the phone would accept it, since the app is linked to that
  domain. The app therefore only answers when the relying party of the request is **exactly** the host of
  the configured server, reached with `https`.
- **The Android origin is configuration.** An app signs `android:apk-key-hash:<SHA-256 of its
  certificate>`. `identity` takes it in `IDENTITY_WEBAUTHN_ORIGINS`; `authkit` compares it as a string.
  An iOS app sends `https://<domain>`, which is already allowed.
- **The association files come from the environment.** The web container writes
  `/.well-known/assetlinks.json` from `AREA_ANDROID_CERT_SHA256` and
  `/.well-known/apple-app-site-association` from `AREA_APPLE_TEAM_ID` at start. No fingerprint is in the
  repository, one image serves every host, and a host without them answers 404.
- **iOS associated domains are a build setting** (`AREA_PASSKEY_DOMAINS`, read by
  `mobile/app.config.js`): Apple puts them in the signed app.
- **Passkeys stay a second step and a re-authentication**, as on the web. The security screen of the app
  manages passkeys, not the authenticator application, as the web page does today.

## Consequences

**Positive**

- The second step and the management of passkeys work in the app without leaving it.
- The server needed little: one origin type and two static files.

**Negative and accepted costs**

- **Self-hosted servers**: passkeys work only on a host with a domain, `https` and the fingerprint of the
  APK. Never with an IP address or `localhost`. On iOS, only the domains written in the build.
- **The APK of `make apk` is signed with a debug key that is public** in the Expo and React Native
  templates. A host that lists its fingerprint lets any app signed with that key and named
  `com.area.mobile` ask for its passkeys (the user still has to unlock). Fine for a test host; production
  needs a release key, kept outside the repository (proposed: a CI secret). Changing the key changes the
  origin and the association file, not the passkeys.
- Expo Go cannot run the app any more: a development build is needed.
- **iOS is not built nor tried**: it needs a Mac and a paid Apple Developer account.

## Related

- [How to configure a host](../mobile/passkeys.md), [second factor](../second-factor.md).
