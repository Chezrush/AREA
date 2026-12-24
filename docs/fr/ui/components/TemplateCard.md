# TemplateCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/TemplateCard.md).

Un AREA tout prêt du store, en affiche.

## Utilisation

```tsx
<TemplateCard name="Never miss a live" tone="mandarine" href="/store/1" chain={<FlowChain … />} />
```

## Props

- `name`, `href`, `overline`, `description`, `level` : texte et destination.
- `chain` : une FlowChain.
- `badges` : des StatusBadge.
- `tone` : son sirop. Éteinte sans lui.
- `size` : `md` (par défaut) ou `lg`, un nom plus grand.

## Notes

Une carte cliquable ne contient aucun autre contrôle. Dites en texte pourquoi un modèle éteint ne peut pas être installé.
