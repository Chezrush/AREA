# RadioGroup

> Traduction. La référence est la [page anglaise](../../../en/ui/components/RadioGroup.md).

Un choix parmi quelques options toutes visibles.

## Utilisation

```tsx
<RadioGroup label={t('notify')} options={options} defaultValue="failures" />
```

## Props

- `label, hint, error` : Libellé visible, aide sous le contrôle et message d’erreur. Le champ est invalide tant que `error` est fourni.
- `options` : `{ id, label, description?, isDisabled? }` ; avec une description, chaque choix a sa ligne et celui retenu est encadré.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `name` : Nom dans un formulaire.
- `isDisabled, isRequired` : États.

## Notes

Les flèches passent d’un choix à l’autre.
