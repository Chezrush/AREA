# CodeInput

> Traduction. La référence est la [page anglaise](../../../en/ui/components/CodeInput.md).

Un code court, une case par chiffre. Un code entier peut être collé.

## Utilisation

```tsx
<CodeInput label={t('code')} digitLabel={(index) => t('digit', { index })} value={code} onChange={setCode} />
```

## Props

- `label`, `digitLabel(index)`.
- `value, onChange`, `length` (6).
- `error?, isDisabled?`.

## Notes

La première case propose le code à usage unique de l’appareil.
