# CheckboxGroup

> Traduction. La référence est la [page anglaise](../../../en/ui/components/CheckboxGroup.md).

Plusieurs cases qui répondent à une même question, sous son libellé.

## Utilisation

```tsx
<CheckboxGroup label={t('roles')} columns={2} value={roles} onChange={setRoles}>
  <Checkbox label={t('ops')} value="ops" />
  <Checkbox label={t('support')} value="support" />
</CheckboxGroup>
```

## Props

- `label`, `hint?`, `error?` : comme pour les autres champs.
- `value`, `defaultValue`, `onChange` : les valeurs cochées.
- `columns` : 1 (par défaut) ou 2, à partir de 640 px.
- `isDisabled`.

## Notes

Pour une case seule, utiliser `Checkbox`.
