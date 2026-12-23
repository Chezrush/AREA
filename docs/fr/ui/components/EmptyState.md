# EmptyState

> Traduction. La référence est la [page anglaise](../../../en/ui/components/EmptyState.md).

Ce qu’affiche une liste vide.

## Utilisation

```tsx
<EmptyState title={t('areas.empty')} body={t('areas.emptyBody')} action={<Button label={t('areas.create')} />} />
```

## Props

- `title, body` : Ce qui manque, et quoi faire.
- `action` : En général un Button.
- `illustration` : Décorative.
- `level` : Niveau du titre, 2 par défaut.

## Notes

Le dessin en gouttes de la Passation est fourni par l’appelant.
