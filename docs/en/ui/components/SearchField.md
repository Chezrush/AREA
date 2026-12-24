# SearchField

A search box with a button that empties it.

## Usage

```tsx
<SearchField label={t('search')} clearLabel={t('search.clear')} onChange={setQuery} />
```

## Props

- `label`: Name of the field.
- `isLabelVisible`: Writes the label above the box, as next to filters. Hidden by default.
- `clearLabel`: Name of the clear button.
- `placeholder`: Example text.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `onSubmit, isDisabled`: Enter key, and state.
- `shortcut`: a key such as `/`, written in the empty box. The page listens to the key.

## Notes

Show an EmptyState when nothing matches.
