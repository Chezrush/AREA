# Meter

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Meter.md).

Une quantité dans un intervalle connu.

## Utilisation

```tsx
<Meter label={t('quota')} value={3} max={5} />
```

## Props

- `label` : Nom.
- `value, max` : `max` vaut 100 par défaut.
- `valueLabel` : Remplace le pourcentage.
- `isLabelHidden, isValueHidden` : garder le libellé pour les technologies d’assistance seulement ; ne pas écrire la valeur.
- `layout` : `inline` est une barre courte avec sa valeur à côté, comme dans une cellule de tableau.
- `dangerFrom, dangerLabel` : à partir de cette valeur la barre passe au rouge, et le mot est lu après la valeur.

## Notes

Pour une attente, utiliser Spinner ou Skeleton.
