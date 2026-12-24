# FilterBar

The filters above a list: `FilterBar`, `FilterSelect` and `FilterToggle`.

## Usage

```tsx
<FilterBar label={t('filters')}>
  <SearchField ... />
  <FilterSelect label={t('role')} options={roles} value={role} onChange={setRole} />
  <FilterToggle label={t('inError')} icon={CircleAlert} isSelected={inError} onChange={setInError} />
</FilterBar>
```

## Props

- `FilterBar`: `label`, `children`.
- `FilterSelect`: `label, separator?, options, value, onChange, isActive?`.
- `FilterToggle`: `label, icon, isSelected, onChange`.

## Notes

In French, pass `separator=" :"` with a no-break space.
