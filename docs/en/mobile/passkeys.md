# Passkeys in the mobile app

What the app does, how to configure a host for it, and what has not been verified
([ADR 0028](../adr/0028-mobile-passkeys.md), #513).

## What the app does

- **Second step**: **Use my passkey** after the password.
- **Settings > Security**: list, add, rename and delete passkeys; a change that needs a recent proof of
  identity asks for the password or a passkey; the recovery codes of a first factor are shown once.
- A phone without passkeys (before Android 9 or iOS 15), a server that is not reached with `https` and a
  domain name, or a server without the passkey routes: a message says so. Codes keep working.

## What it needs

| Need | Why |
| --- | --- |
| A development build or the APK | The module has native code: **Expo Go cannot run it** |
| A host with a domain and `https` | A passkey belongs to a domain; an IP address or `localhost` never works |
| That host to name the app | Android and iOS fetch the association files below |
| Android: a service that keeps passkeys (such as Google Password Manager) and a screen lock | Credential Manager asks it |
| iOS: a paid Apple Developer account and a Mac | The associated domains are signed into the app |

The server address is chosen in the app, so **not every server works**: each one must list the certificate
of the app it is used with, and on iOS its domain must have been written into the build.

## Configure a host for Android

1. **Read the fingerprint of the certificate that signed the APK** (`apksigner` is in the
   `build-tools` of the Android SDK):

   ```sh
   apksigner verify --print-certs area.apk
   # Signer #1 certificate SHA-256 digest: <64 hexadecimal characters>
   ```

   The APK of `make apk` is signed with the public debug key of the Expo template (measured on 2026-12-29:
   `FA:C6:17:45:DC:09:03:78:6F:B9:ED:E6:2A:96:2B:39:9F:73:48:F0:BB:6F:89:9B:83:32:66:75:91:03:3B:9C`, the
   same on every build): use it for a test host only. For production, create a key with `keytool -genkeypair`, keep it out of the repository, re-sign
   with `apksigner sign --ks <keystore> --out area-release.apk area.apk`, and use that fingerprint.
2. **Compute the origin of the app** from the same fingerprint:

   ```sh
   FINGERPRINT=<the fingerprint>
   echo "android:apk-key-hash:$(printf %s "$FINGERPRINT" | tr -d ':' | xxd -r -p | base64 | tr '+/' '-_' | tr -d '=')"
   ```
3. **Set both in the `.env` of the host** (`/opt/area/<environment>/.env`, next to `AREA_HOST`):

   ```sh
   AREA_ANDROID_CERT_SHA256=<the fingerprint>
   AREA_ANDROID_ORIGIN=android:apk-key-hash:<the hash>
   ```

   Several certificates: separate the fingerprints with commas, and the origins too.
4. **Deploy again** so that `web` and `identity` restart. `identity` refuses to start on a malformed
   origin; `web` logs a malformed fingerprint and serves no file.
5. **Check**:

   ```sh
   curl -i https://<host>/.well-known/assetlinks.json   # 200, Content-Type: application/json, no redirect
   curl "https://digitalassetlinks.googleapis.com/v1/statements:list?source.web.site=https://<host>&relation=delegate_permission/common.get_login_creds"
   ```

   Android caches the file: reinstall the app after changing it.

The development stack (`make dev`) passes `AREA_ANDROID_CERT_SHA256` to `web` and
`IDENTITY_WEBAUTHN_ORIGINS` to `identity`, but a phone needs a public `https` domain: a tunnel with a
fixed name, set as `IDENTITY_WEBAUTHN_RP_ID`, with `https://<name>` and the app origin in
`IDENTITY_WEBAUTHN_ORIGINS`.

## Configure iOS

1. Set `AREA_APPLE_TEAM_ID` (10 characters, from the Apple Developer account) in the `.env` of the host and
   deploy: the host serves `/.well-known/apple-app-site-association` for `com.area.mobile`.
2. Build the app with the domains it may use, on a Mac or with EAS:

   ```sh
   AREA_PASSKEY_DOMAINS=area.example,staging.area.example npx expo prebuild --platform ios
   ```

   With EAS, set the variable in the build environment. The bundle identifier `com.area.mobile` needs the
   Associated Domains capability.

Apple fetches the file through its own cache, which may take a day.

## Verified, and not verified

| Verified | How |
| --- | --- |
| Logic of the app, module replaced by a double | `pnpm --filter mobile test` |
| Android origin accepted, another certificate refused | `make -C authkit test` |
| Association files written, malformed values refused | `bash web/nginx/app-links.test.sh` |
| Android release APK builds with the module | `docker build -f mobile/Dockerfile .` |

**Not verified**: no passkey was created or used on a phone or an emulator, against staging or anywhere;
iOS was never built; TalkBack and VoiceOver were not tried. The "go" of ticket #513 is still to be decided
after a try on a real Android phone.
