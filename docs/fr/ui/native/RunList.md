# RunList et RunRow (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/RunList.md).

Les exécutions d’un jour, une par ligne, comme sur l’écran d’historique.

## Utilisation

```tsx
<RunList title={t('history.today')}>
  <RunRow time="14:20" title={area.name} subtitle={summary} status={badge} mark={drop} onPress={open} />
</RunList>
```

## Props

- `RunList` : `title` (le jour, un en-tête) ou `label` ; les enfants sont des `RunRow`.
- `RunRow` : `title`, `subtitle`, `time`, `status` (StatusBadge), `detail`, `mark` (ServiceDrop), `onPress`. Le `subtitle` est facultatif.

## Sur mobile

`onPress` remplace le `href` du web, et `mark` remplace sa `chain`, que le web masque sur un écran étroit. Une réussite est écrite nue. Équivalent web : `RunList` dans `@area/ui`.
