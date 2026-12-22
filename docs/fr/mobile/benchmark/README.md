> **Traduction** de [`mobile/benchmark/README.md`](../../../en/mobile/benchmark/README.md). En cas d'écart, la version anglaise fait foi.

# PoC client mobile : Expo vs React Native vs SwiftUI

Preuve pratique accompagnant [`../choix-techno-mobile.md`](../choix-techno-mobile.md) et
l'[ADR 0002](../../adr/0002-technologie-client-mobile.md). Le **même écran** est écrit dans les trois
stacks ; un script de quelques secondes les compare.

| Stack | Source |
|---|---|
| Expo (SDK 58, React Native 0.88.1) | [`poc/expo/App.tsx`](../../../en/mobile/benchmark/poc/expo/App.tsx) |
| React Native (0.88.1, sans Expo) | [`poc/rn/App.tsx`](../../../en/mobile/benchmark/poc/rn/App.tsx) : même fichier à deux imports près |
| SwiftUI | [`poc/swiftui/PocSwiftUI/PocSwiftUIApp.swift`](../../../en/mobile/benchmark/poc/swiftui/PocSwiftUI/PocSwiftUIApp.swift) |

L'écran : champ « adresse du serveur », `GET /workflows`, un interrupteur par workflow
(`PUT /workflows/{id}/enabled`), textes FR/EN selon la langue du système, libellés accessibles. C'est
le cœur du rôle du mobile dans AREA, qui pilote les workflows sans les construire.

## Lancer

```bash
cd docs/en/mobile/benchmark
./compare.sh
```
