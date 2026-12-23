# Select

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Select.md).

Un choix unique dans une liste qui s’ouvre.

## Utilisation

```tsx
<Select label={t('language')} placeholder={t('choose')} options={languages} value={lang} onChange={setLang} />
```

## Props

- `label, hint, error` : Libellé visible, aide sous le contrôle et message d’erreur. Le champ est invalide tant que `error` est fourni.
- `options` : `{ id, label, isDisabled? }`.
- `placeholder` : Affiché tant que rien n’est choisi.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `name` : Nom dans un formulaire.
- `isDisabled, isRequired` : États.

## Notes

Préférer RadioGroup de deux à quatre choix, Combobox pour une longue liste.
