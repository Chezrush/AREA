# DataTable

> Traduction. La référence est la [page anglaise](../../../en/ui/components/DataTable.md).

Des enregistrements comparés colonne par colonne.

## Utilisation

```tsx
<DataTable label={t('runs')} columns={columns} rows={rows} emptyLabel={t('runs.none')} />
```

## Props

- `label` : Nom du tableau.
- `columns` : `{ key, label, isSortable?, align?, isHiddenOnSmall?, isHiddenOnMedium? }` (les deux dernières masquent la colonne sous 640 px et sous 1240 px) ; la première nomme la ligne.
- `rows` : `{ id, cells, textValue? }` ; `textValue` nomme la ligne pour la frappe au clavier et le déplacement quand sa première cellule n’est pas du texte.
- `sort, onSortChange` : Le parent trie.
- `selection` : `{ selected, onChange, rowLabel, allLabel }` ajoute des cases.
- `reorder` : `{ onReorder, handleLabel, columnLabel }` ajoute une poignée à chaque ligne ; on les déplace à la souris ou au clavier, et le parent garde le nouvel ordre.
- `onRowAction(id)` : ouvre une fiche, au clic ou avec Entrée ; avec `selection`, dès qu’une ligne est cochée, le clic coche à la place. Quand le focus est dans le tableau, J et K passent d’une ligne à l’autre.
- `current` : `{ id, label }` met en évidence la ligne dont le détail est à côté du tableau ; `label` est lu après son nom.
- `footer` : sous les lignes, par exemple une `Pagination`.
- `isLoading, loadingLabel` : tant qu’il n’y a aucune ligne, la forme du tableau, une barre par colonne, et `loadingLabel` annoncé. Les lignes rafraîchies restent.
- `emptyLabel` : texte sans ligne.

## Notes

La matrice de la Passation est `PermissionMatrix`. La page compose les autres états d’une liste : quand les filtres ne trouvent rien, afficher à la place du tableau un `EmptyState` avec un moyen de les effacer ; quand le chargement échoue, afficher à la place un `Notice` avec un bouton pour réessayer.
