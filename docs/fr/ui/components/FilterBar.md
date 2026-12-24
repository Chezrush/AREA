# FilterBar

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FilterBar.md).

Les filtres au-dessus d’une liste : `FilterBar`, `FilterSelect` et `FilterToggle`.

## Utilisation

```tsx
<FilterBar label={t('filters')}>
  <SearchField ... />
  <FilterSelect label={t('role')} options={roles} value={role} onChange={setRole} />
  <FilterToggle label={t('inError')} icon={CircleAlert} isSelected={inError} onChange={setInError} />
</FilterBar>
```

## Props

- `FilterBar` : `label`, `children`.
- `FilterSelect` : `label, separator?, options, value, onChange, isActive?`.
- `FilterToggle` : `label, icon, isSelected, onChange`.

## Notes

En français, passer `separator=" :"` avec une espace insécable.
