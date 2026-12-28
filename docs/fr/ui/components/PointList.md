# PointList

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PointList.md).

De courtes lignes de faits, comme des permissions.

## Utilisation

```tsx
<PointList title="What AREA can do" points={[{ id: 'a', text: 'Read issues', marker: 'check' }]} />
```

## Props

- `title` : au-dessus de la liste, et son nom.
- `points` : `{ id, text, marker?, icon?, markerLabel? }` ; `icon` dessine le sujet de la ligne, à la place d’une coche ou d’une croix.
- `titleLevel` : Fait du titre un intertitre, 3 ou 4.

## Notes

Une croix ou une coche n’est pas lue : donnez `markerLabel` quand une liste mélange les deux.
