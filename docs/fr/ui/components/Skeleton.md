# Skeleton

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Skeleton.md).

La forme d'un contenu en cours de chargement.

## Utilisation

```tsx
<div aria-busy={isLoading}>{isLoading ? <Skeleton rows={3} height="row" /> : list}</div>
```

## Props

- `rows` : Nombre de blocs, 1 par défaut.
- `height` : `text` (défaut), `row`, `card`.

## À faire

Mettre `aria-busy` sur la région qui charge.

## À éviter

Un squelette pour une action courte (utiliser `Spinner`).

## Écart avec la Passation

`height` est une des trois hauteurs nommées et non une valeur libre, et les blocs pulsent au lieu de scintiller.
