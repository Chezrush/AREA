# PreferenceGrid

Switches in a table: what to be told about, and how.

## Usage

```tsx
<PreferenceGrid label={t('notifications')} rowHeading={t('when')} columns={channels} rows={events} isOn={isOn} onChange={set} switchLabel={(row, column) => `${row.title}, ${column.label}`} />
```

## Props

- `label`, `rowHeading`: Name of the table and heading of the first column.
- `columns`: `{ id, label }`. `rows`: `{ id, title, description? }`.
- `isOn(rowId, columnId)`, `onChange(rowId, columnId, isOn)`.
- `switchLabel(row, column)`: Name of one switch.
- `isDisabled`.

## Notes

The table scrolls sideways when it does not fit.
