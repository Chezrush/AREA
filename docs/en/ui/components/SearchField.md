# SearchField

A search box with a button that empties it.

## Usage

```tsx
<SearchField label={t('search')} clearLabel={t('search.clear')} onChange={setQuery} />
```

## Props

- `label`: Name of the field, not shown.
- `clearLabel`: Name of the clear button.
- `placeholder`: Example text.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `onSubmit, isDisabled`: Enter key, and state.

## Notes

Show an EmptyState when nothing matches.
