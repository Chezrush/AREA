# PageHeader

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PageHeader.md).

Le haut d’une page : titre affiche, introduction et actions.

## Utilisation

```tsx
<PageHeader title="My services" intro="…" actions={<Button … />} />
```

## Props

- `title`, `size` : voir PosterTitle.
- `back` : `{ href, label }` de la page parente.
- `leading`, `overline`, `intro`, `meta`, `actions` : ce qui entoure le titre.
- Avec `size="giant"`, l’`intro` se place à côté du titre quand il y a la place.
- `actionsAlign` : les actions s’alignent sur le bas (défaut) ou le milieu du bloc de titre.

## Notes

Un seul par page : le titre est son titre de niveau 1.
