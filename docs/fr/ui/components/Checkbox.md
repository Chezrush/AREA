# Checkbox

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Checkbox.md).

Une case cochée ou non, avec son libellé.

## Utilisation

```tsx
<Checkbox label={t('signin.remember')} onChange={setRemember} />
```

## Props

- `label` : Libellé visible.
- `error` : Ce qui ne va pas ; la case est invalide tant qu’il est fourni.
- `isSelected, defaultSelected, onChange` : Valeur.
- `isIndeterminate` : Une partie d’un groupe est cochée.
- `isDisabled, isRequired, name, value` : Comme sur un champ HTML.

## Notes

Pour un allumage immédiat, utiliser Switch.
