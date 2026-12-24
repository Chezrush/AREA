# DividedList

> Traduction. La référence est la [page anglaise](../../../en/ui/components/DividedList.md).

Des lignes séparées par un filet, à l’intérieur d’une surface : progression d’une tâche, échecs et
leurs nombres, appareils, dernières exécutions.

## Utilisation

```tsx
<Panel title={t('progress')}>
  <DividedList>
    <DividedRow leading={drop} title="AREA" subtitle={t('areas')} trailing={badge} />
  </DividedList>
</Panel>
```

## Props

- `DividedList` : `label` quand aucun titre autour ne nomme la liste, et ses lignes.
- `DividedRow` : `title`, `subtitle`, `leading`, `trailing`, et `children` sous le texte.
- `isProse` : le titre est un texte courant, par exemple une note, et le sous-titre dit qui l’a écrit.
- `isWrapping` : pour plusieurs contrôles dans `trailing` ; ils passent sous le texte quand la ligne est trop étroite.

## Notes

Elle ne dessine pas de surface : la placer dans un `Panel` ou une `Card`. Pour des lignes qui sont une
surface à elles seules ou qui mènent quelque part, utiliser `List` et `ListRow`.
