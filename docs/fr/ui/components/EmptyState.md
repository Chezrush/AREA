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
- `illustration` : Décorative, trois gouttes par défaut ; `null` la retire.
- `level` : Niveau du titre, 2 par défaut.
- `size` : `full` (par défaut), ou `compact` pour la carte d’une liste ou d’un panneau.
- `icon` : L’icône de la goutte unique d’une carte compacte.
- `lead` : Une phrase en gras au-dessus du texte d’une carte compacte, par exemple pourquoi un rôle n’ouvre pas une section.

## Notes

Une carte sur la page, avec un titre affiche. Une carte compacte avec un `lead` est plus étroite que la page.
