# IconPicker

> Traduction. La référence est la [page anglaise](../../../en/ui/components/IconPicker.md).

Une icône parmi quelques-unes, par exemple celle d’un nouveau lien.

## Utilisation

```tsx
<IconPicker label={t('icon')} choices={choices} value={icon} onChange={setIcon} />
```

## Props

- `label, hint?, error?`.
- `choices` : `{ id, label, icon }`.
- `value, defaultValue, onChange, isDisabled`.

## Notes

Un groupe de boutons radio : les flèches passent d’une icône à l’autre.
