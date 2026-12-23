# DataTable

Records compared column by column.

## Usage

```tsx
<DataTable label={t('runs')} columns={columns} rows={rows} emptyLabel={t('runs.none')} />
```

## Props

- `label`: Name of the table.
- `columns`: `{ key, label, isSortable?, align? }`; the first names the row.
- `rows`: `{ id, cells }`.
- `sort, onSortChange`: The parent sorts.
- `selection`: `{ selected, onChange, rowLabel, allLabel }` adds boxes.
- `isLoading, emptyLabel`: Skeleton while there is no row yet (rows being refreshed stay), and text without rows.

## Notes

The matrix variant and the error state of the handover are not built: show a Notice above the table.
