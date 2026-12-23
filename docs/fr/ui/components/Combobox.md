# Combobox

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Combobox.md).

Un choix unique dans une liste filtrée par la saisie.

## Utilisation

```tsx
<Combobox label={t('service')} openLabel={t('service.show')} emptyLabel={t('service.none')} options={services} />
```

## Props

- `label, hint, error` : Libellé visible, aide sous le contrôle et message d’erreur. Le champ est invalide tant que `error` est fourni.
- `options` : `{ id, label, isDisabled? }`.
- `openLabel, emptyLabel` : Nom du bouton d’ouverture, et texte quand rien ne correspond.
- `placeholder` : Exemple.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `isDisabled, isRequired` : États.

## Notes

Ajouté à l’inventaire de la Passation : les longues listes de services et de membres en ont besoin.
