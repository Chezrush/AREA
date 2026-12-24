# TwoPane (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/TwoPane.md).

Une liste et le détail d'un de ses éléments.

## Utilisation

```tsx
<TwoPane list={areas} detail={detail} isDetailShown={selected !== undefined} />
```

## Props

- `list`, `detail`.
- `isDetailShown` : lequel montre un écran étroit.

## Sur mobile

Côte à côte à partir de 700 dp (tablette) ; un téléphone ou un écran plié en montre un.

La largeur qui compte est celle du composant (la fenêtre tant qu'il n'est pas mesuré) : un écran scindé n'affiche qu'un panneau.
