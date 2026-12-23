# KeyValue

> Traduction. La référence est la [page anglaise](../../../en/ui/components/KeyValue.md).

Des informations sur un objet, chacune avec son nom.

## Utilisation

```tsx
<KeyValue rows={[{ label: t('trigger'), value: trigger }]} />
```

## Props

- `rows` : `{ label, value }` ; les libellés sont uniques.
- `layout` : `columns` (défaut) ou `stacked`.

## Notes

Rendu en `dl`, `dt`, `dd`.
