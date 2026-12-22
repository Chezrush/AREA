# Mobile client PoC: Expo vs React Native vs SwiftUI

Practical proof accompanying [`../choix-techno-mobile.md`](../choix-techno-mobile.md) and
[ADR 0002](../../adr/0002-technologie-client-mobile.md). The **same screen** is written in the three
stacks; a script of a few seconds compares them.

| Stack | Source |
|---|---|
| Expo (SDK 58, React Native 0.88.1) | [`poc/expo/App.tsx`](poc/expo/App.tsx) |
| React Native (0.88.1, without Expo) | [`poc/rn/App.tsx`](poc/rn/App.tsx): same file apart from two imports |
| SwiftUI | [`poc/swiftui/PocSwiftUI/PocSwiftUIApp.swift`](poc/swiftui/PocSwiftUI/PocSwiftUIApp.swift) |

The screen: a "server address" field, `GET /workflows`, one switch per workflow
(`PUT /workflows/{id}/enabled`), FR/EN texts depending on the system language, accessible labels. This is
the core of the mobile client's role in AREA, which controls workflows without building them.

## Run

```bash
cd docs/en/mobile/benchmark
./compare.sh
```
