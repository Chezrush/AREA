# SearchField

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SearchField.md).

Une zone de recherche avec un bouton qui la vide.

## Utilisation

```tsx
<SearchField label={t('search')} clearLabel={t('search.clear')} onChange={setQuery} />
```

## Props

- `label` : Nom du champ.
- `isLabelVisible` : Écrit le libellé au-dessus de la zone, comme à côté de filtres. Masqué par défaut.
- `clearLabel` : Nom du bouton qui vide.
- `placeholder` : Exemple.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `onSubmit, isDisabled` : Touche Entrée, et état.
- `shortcut` : une touche comme `/`, écrite dans la case vide. C’est la page qui écoute la touche.

## Notes

Afficher un EmptyState quand rien ne correspond.
