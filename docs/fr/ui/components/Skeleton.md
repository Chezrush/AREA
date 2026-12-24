# Skeleton

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Skeleton.md).

La forme d'un contenu en cours de chargement.

## Utilisation

```tsx
<div aria-busy={isLoading}>{isLoading ? <Skeleton rows={3} height="row" /> : list}</div>
```

## Props

- `rows` : Nombre de blocs, 1 par défaut.
- `height` : `text` (défaut), `row`, `card`, `item` (une ligne de liste entière : goutte, deux lignes et une pastille), `banner` et `tile` (le modèle mis en avant et les cartes du Store).

## À faire

Mettre `aria-busy` sur la région qui charge.

## À éviter

Un squelette pour une action courte (utiliser `Spinner`).

## Écart avec la Passation

`height` est une des six formes nommées et non une valeur libre.
