# ListRow

One line of a `List`.

## Usage

```tsx
<List label={t('members')}>
  <ListRow title={name} subtitle={role} trailing={<Switch label={label} />} />
</List>
```

## Props

- `title, subtitle`: Text, or a `Highlight` of it.
- `leading, trailing`: Before and after the text; a control in `trailing` keeps its own press.
- `href`: Where the whole row leads, with a chevron.
- `onPress`: Makes the whole row a button, for a choice made in place.
- `List: label`: Names the list.
- `List isBare`: No surface, only divided rows, inside a card or a panel.

## Notes

For rows compared by columns, use DataTable.
