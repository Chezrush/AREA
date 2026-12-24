# Widget (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Widget.md).

L’apparence des widgets de l’écran d’accueil. **Ce ne sont pas des widgets** : un vrai widget demande du code natif (WidgetKit en SwiftUI sur iOS, Glance ou RemoteViews sur Android) et ne peut pas exécuter de composants React Native. Ils servent de référence à ce code et d’aperçu dans l’application.

## Utilisation

```tsx
<SwitchWidget size="small" name={area.name} isOn stateLabel={t('area.active')} toggleLabel={t('area.toggle')} />
```

## Props

- Tous : `size` (`small`, `medium`, `large`), `onPress`.
- `SwitchWidget` : un AREA et son interrupteur ; le grand format liste ses `runs`. `RunsWidget` : dernières exécutions (1, 3 ou 7 selon la taille). `staleLabel` dit que les données sont anciennes.
- `SummaryWidget` : échecs, réussites, AREA actifs ; le grand format ajoute les `runs` sous `runsLabel`. `staleLabel` dit que les données sont anciennes.
- `ReconnectWidget` : un service qui a perdu son accès ; le grand format liste les `points` (icône et phrase), `staleLabel` dit que les données sont anciennes.
- `MessageWidget` : vide ou déconnecté. `icon` est dans un disque, `isResolved` écrit le titre comme une bonne nouvelle, `isPoster` en affiche, `isSignedOut` place le grand disque au-dessus du surtitre et de son icône.
- `LockWidget` : l’écran verrouillé iOS, `shape` `circular`, `rectangular` ou `inline`, lu en une phrase par `label` ; un circulaire peut se passer d’`icon`.

## Sur mobile

Avec `onPress`, toucher n’importe où ouvre le widget ; les lecteurs d’écran trouvent un bouton qui dit tout ce qui est écrit, à côté des commandes.

Les tailles suivent les planches de chaque plateforme. `WidgetAppearance colours="tinted"` (iOS) ou `"dynamic"` (Android) donne un aperçu des couleurs que le système applique aux widgets qu’il contient ; les couleurs dynamiques sont un exemple tiré d’un seul fond d’écran vert. Un `LockWidget` `rectangular` peut aussi se passer d’`icon`.
