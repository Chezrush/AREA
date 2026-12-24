# DataTable

Records compared column by column.

## Usage

```tsx
<DataTable label={t('runs')} columns={columns} rows={rows} emptyLabel={t('runs.none')} />
```

## Props

- `label`: Name of the table.
- `columns`: `{ key, label, isSortable?, align?, isHiddenOnSmall?, isHiddenOnMedium? }`; the first names the row. The two last leave the column out under 640 px and under 1240 px.
- `rows`: `{ id, cells, textValue? }`; `textValue` names the row for type-ahead and dragging when its first cell is not text.
- `sort, onSortChange`: The parent sorts.
- `selection`: `{ selected, onChange, rowLabel, allLabel }` adds boxes.
- `reorder`: `{ onReorder, handleLabel, columnLabel }` adds a drag handle to each row; rows move by dragging or with the keyboard, and the parent keeps the new order.
- `onRowAction(id)`: opens a record, on a press or Enter; with `selection`, once a row is ticked, a press ticks instead. While the focus is in the table, J and K move from row to row.
- `current`: `{ id, label }` highlights the row whose detail is beside the table; `label` is read after its name.
- `footer`: under the rows, such as a `Pagination`.
- `isLoading, loadingLabel`: while there is no row yet, the shape of the table, one bar per column, and `loadingLabel` announced. Rows being refreshed stay.
- `emptyLabel`: text without rows.

## Notes

The matrix of the handover is `PermissionMatrix`. The other states of a list are composed by the page: when filters match nothing, show an `EmptyState` with a way to clear them instead of the table; when loading fails, show a `Notice` with a retry button instead of the table.
