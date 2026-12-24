# Chip

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Chip.md).

Une étiquette courte : une catégorie, une valeur, une adresse déjà saisie.

## Utilisation

```tsx
<Chip label="Discord" />
```

## Props

- `label, icon` : Texte et icône Lucide facultative.
- `variant` : `solid` (défaut), `soft`, `bare`, `field` (une valeur saisie dans un champ, aux petits coins).
- `tone` : Une couleur de sirop, qui fait de l’étiquette un tag. Elle remplace les couleurs de la variante.
- `onRemove, removeLabel` : Ajoute un bouton de retrait ; le libellé est alors obligatoire.
- `isLarge` : Une puce plus haute.
- `href` : Fait de la puce un lien, par exemple vers l’AREA qu’elle nomme. Pas avec `onRemove`.

## À faire

Garder un libellé d'un ou deux mots.

## À éviter

Une étiquette comme action principale.

## Écart avec la Passation

L'étiquette de filtre sélectionnable de la Passation n'est pas là : les filtres viennent avec `SegmentedControl`. Le bouton de retrait est dessiné à 26 px, avec une cible de 44 px. Elle couvre aussi le besoin « Badge ».
