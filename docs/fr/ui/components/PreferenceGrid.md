# PreferenceGrid

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PreferenceGrid.md).

Des interrupteurs dans un tableau : de quoi être prévenu, et comment.

## Utilisation

```tsx
<PreferenceGrid label={t('notifications')} rowHeading={t('when')} columns={channels} rows={events} isOn={isOn} onChange={set} switchLabel={(row, column) => `${row.title}, ${column.label}`} />
```

## Props

- `label`, `rowHeading` : nom du tableau et titre de la première colonne.
- `columns` : `{ id, label }`. `rows` : `{ id, title, description? }`.
- `isOn(rowId, columnId)`, `onChange(rowId, columnId, isOn)`.
- `switchLabel(row, column)` : nom d’un interrupteur.
- `isDisabled`.

## Notes

Le tableau défile horizontalement quand il ne tient pas.
