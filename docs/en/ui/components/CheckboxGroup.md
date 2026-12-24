# CheckboxGroup

Several boxes that answer one question, under its label.

## Usage

```tsx
<CheckboxGroup label={t('roles')} columns={2} value={roles} onChange={setRoles}>
  <Checkbox label={t('ops')} value="ops" />
  <Checkbox label={t('support')} value="support" />
</CheckboxGroup>
```

## Props

- `label`, `hint?`, `error?`: as for the other fields.
- `value`, `defaultValue`, `onChange`: the ticked values.
- `columns`: 1 (default) or 2, from 640 px.
- `isDisabled`.

## Notes

For one box alone, use `Checkbox`.
