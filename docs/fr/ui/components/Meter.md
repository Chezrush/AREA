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

## Notes

Pour une attente, utiliser Spinner ou Skeleton.
