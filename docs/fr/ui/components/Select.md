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
- `icon` : Icône décorative avant la valeur.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `name` : Nom dans un formulaire.
- `isDisabled, isRequired` : États.
- `isLabelVisible` (`true` par défaut) : Masque le libellé, qui nomme toujours le champ. `isLabelInline` : Le libellé à côté du champ.
- `options[].lang` : Langue d’un libellé qui n’est pas dans la langue de la page.
- `groups` : `{ id, label, options }`, après `options`. La valeur choisie s’écrit `groupe · option`.
- `requiredLabel` : Lu avec le champ, comme « Obligatoire » : un bouton ne peut pas être marqué obligatoire.

## Notes

Préférer RadioGroup de deux à quatre choix, Combobox pour une longue liste.
