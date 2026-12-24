# TextField

> Traduction. La référence est la [page anglaise](../../../en/ui/components/TextField.md).

Une saisie de texte avec libellé, sur une ligne ou plusieurs.

## Utilisation

```tsx
<TextField label={t('account.email')} type="email" error={emailError} />
```

## Props

- `label, hint, error` : Libellé visible, aide sous le contrôle et message d’erreur. Le champ est invalide tant que `error` est fourni.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `placeholder, icon, action` : Exemple, icône décorative avant, contrôle après.
- `labelAction` : Une commande au bout de la ligne du libellé, par exemple un ToolButton qui insère une valeur.
- `isMultiline` : Rend une zone de texte.
- `type, name, autoComplete, isReadOnly, onBlur` : Comme sur un champ HTML.
- `isDisabled, isRequired` : États.

## Notes

Une erreur dit quoi faire, par exemple « Ajoutez un @ et un domaine ». Un exemple ne remplace jamais le libellé. Un champ en erreur tremble une fois, sauf si les animations sont réduites.
