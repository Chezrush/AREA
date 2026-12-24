# Checkbox (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Checkbox.md).

Une case cochée ou non, avec son libellé.

## Utilisation

```tsx
<Checkbox label={t('signup.terms')} isSelected={accepted} onChange={setAccepted} />
```

## Props

- `label`, `error`.
- `isSelected`, `defaultSelected`, `isIndeterminate`, `onChange`, `isDisabled`.

## Sur mobile

Pas de `name`, `value` ni `isRequired` : l'écran valide. Équivalent web : [`Checkbox`](../components/Checkbox.md).
