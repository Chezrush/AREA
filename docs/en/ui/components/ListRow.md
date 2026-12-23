# ListRow

One line of a `List`.

## Usage

```tsx
<List label={t('members')}>
  <ListRow title={name} subtitle={role} trailing={<Switch label={label} />} />
</List>
```

## Props

- `title, subtitle`: Text.
- `leading, trailing`: Before and after the text; `trailing` stays outside the link.
- `href`: Where the text leads.
- `List: label`: Names the list.

## Notes

For rows compared by columns, use DataTable.
