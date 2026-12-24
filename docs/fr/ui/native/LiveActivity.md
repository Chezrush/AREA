# LiveActivity (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/LiveActivity.md).

L’apparence d’une exécution suivie hors de l’application. **Ce ne sont pas des Live Activities** : les vraies demandent du code natif (ActivityKit et SwiftUI sur iOS, une notification à style de progression sur Android). Ils servent de référence à ce code et d’aperçu dans l’application.

## Utilisation

```tsx
<LiveActivity appName="AREA" state={stepLabel} title={area.name} progress={{ current: 3, total: 4, label: stepLabel }} />
```

## Props

- `LiveActivity` : la carte de l’écran verrouillé iOS, pour une étape en cours ou une revue en attente.
- `DynamicIsland` : `form` `compact`, `minimal` ou `expanded`.
- `LiveUpdate` : la notification Android avec un segment par étape, deux actions au plus.
- `ProgressSteps` : points et traits des surfaces iOS.
- `outcome` (`succeeded`, `failed`) sur la carte et l’île : l’exécution est finie, en pistache ou grenadine. Le dire aussi avec des mots.
- `StatusBarChip` : la puce de barre d’état d’Android, sept caractères au plus.
- `LiveActivity` accepte aussi `attempts` (un segment par essai), `countdown` (valeur et légende à côté du titre), et `onPress` avec `openLabel` pour ouvrir l’exécution. `DynamicIsland` accepte `attempts` en forme étendue.
- `LiveUpdate` : `progress` est facultatif ; `bar` vaut `segments`, `continuous` ou `classic` ; `isExpanded`, `onToggle` et `toggleLabel` replient ses actions.

## Sur mobile

Ils ne portent jamais le contenu d’un message.
