# KeyValue

> Traduction. La référence est la [page anglaise](../../../en/ui/components/KeyValue.md).

Des informations sur un objet, chacune avec son nom.

## Utilisation

```tsx
<KeyValue rows={[{ label: t('trigger'), value: trigger }]} />
```

## Props

- `rows` : `{ label, value }` ; les libellés sont uniques.
- `labelWidth` : `sm` (défaut), `md` ou `lg` ; sous 640 px tout s’empile.
- `layout` : `columns` (défaut) ou `stacked`.

## Notes

Rendu en `dl`, `dt`, `dd`.
