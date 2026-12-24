# StoreCard (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/StoreCard.md).

Un modèle du store.

## Utilisation

```tsx
<StoreCard color="litchi" title={name} subtitle={services} illustration={drops} onPress={open} />
```

## Props

- `title`, `subtitle`, `color`, `illustration` (décorative).
- `index` : place dans la grille, pour que les cartes arrivent l’une après l’autre.
- Tuile : `onPress`.
- Mise en avant : `badge` (`label`, `icon?`) et `action`.

## Sur mobile

Disposer les tuiles par deux ; chacune prend `flex: 1`. Une carte monte, sa couleur se verse et elle cède sous le doigt ; en mouvement réduit rien ne bouge. Un mot long réduit le titre.
