# FeatureCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FeatureCard.md).

Une idée ou une tâche menée par une goutte : un rôle, un export, une explication.

## Utilisation

```tsx
<FeatureCard icon={Crown} title="Owner">…</FeatureCard>
```

## Props

- `icon`, `tone` : la goutte.
- `title`, `level`, `children` : le contenu.
- `size` : `sm` (défaut) ou `lg` (titre affiche).
- `layout` : `column` (défaut) ou `row`.
- `isOutlined` : une bordure au lieu d’une surface.
- `layout="inline"` avec `separator` : Le titre s’enchaîne avec le texte.

## Notes

L’icône est décorative.
