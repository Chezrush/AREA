# PosterTitle

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PosterTitle.md).

Un titre affiche dont les lettres montent les unes après les autres.

## Utilisation

```tsx
<PosterTitle size="hero">My services</PosterTitle>
```

## Props

- `children` : Le titre. Un saut de ligne commence une nouvelle ligne.
- `level` : 1 (défaut), 2 ou 3.
- `size` : `giant` (pages de connexion), `hero` (défaut) ou `page`.
- `tone` : `ink` (défaut), ou `muted` pour une phrase d’affiche qui n’est pas le titre de la page.
- `size="auth"` : Le très grand titre des pages de connexion.
- `size="signIn"` : le plus grand, pour le mot unique de la page de connexion.

## Notes

Les technologies d’assistance lisent le titre entier une seule fois. Les lettres restent fixes si le mouvement est réduit.
