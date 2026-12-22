# Mobile conventions

Complements `docs/en/CODE_CONTRACT.md` (§ 4, 7, 10, 12, 13). If they disagree, the contract wins.

## Commands

| Command | Effect |
|---|---|
| `pnpm --filter mobile start` | Expo dev server (development build, not Expo Go, once native modules exist) |
| `pnpm --filter mobile check` | `tsc --noEmit` + Biome + Jest |
| `make apk` | builds the APK through the `mobile-builder` Compose service |

## Where things go

```
mobile/
  app/            Expo Router routes
  src/features/   same feature split as web
  src/i18n/       en.json, fr.json (same keys as web)
  modules/<name>/ native modules (Kotlin / Swift), only with a justification in the PR
```

## Scope

- The mobile app **lists, enables, disables and shows the history** of workflows. It never builds workflows (subject rule).
- It counts in the evaluation: the less complete client sets the score. Everything listed in `/about.json` must be visible here.

## Rules of thumb

- Tokens only in `expo-secure-store`; login through `expo-auth-session` (PKCE) and App Links / Universal Links.
- Server address configurable on first launch; checked with `/health` and `/about.json`.
- Android first; iOS-specific extras (widgets, Live Activities, App Intents) only after the MVP.
- Every exported function, hook, component and type has a TSDoc comment; inside a body, a comment gives a non-obvious reason, never a paraphrase of the code (contract §§ 4 and 10).
- Test with TalkBack and VoiceOver before marking an accessibility ticket done.
