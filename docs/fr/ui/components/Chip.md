# Chip

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Chip.md).

Une étiquette courte : une catégorie, une valeur, une adresse déjà saisie.

## Utilisation

```tsx
<Chip label="Discord" />
```

## Props

- `label, icon` : Texte et icône Lucide facultative.
- `variant` : `solid` (défaut), `soft`, `bare`.
- `onRemove, removeLabel` : Ajoute un bouton de retrait ; le libellé est alors obligatoire.

## À faire

Garder un libellé d'un ou deux mots.

## À éviter

Une étiquette comme action principale.

## Écart avec la Passation

L'étiquette de filtre sélectionnable de la Passation n'est pas là : les filtres viennent avec `SegmentedControl`. Le bouton de retrait fait 32 px, sous la cible de 44 px. Elle couvre aussi le besoin « Badge ».
