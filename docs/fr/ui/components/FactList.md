# FactList

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FactList.md).

Ce qu’une action va faire, une ligne par effet, par exemple avant une confirmation.

## Utilisation

```tsx
<FactList facts={[{ icon: Trash2, text: t('delete.areas') }]} />
```

## Props

- `facts` : `{ icon, text }` ; les textes sont uniques.

## Notes

Les icônes sont décoratives : le texte dit tout.
