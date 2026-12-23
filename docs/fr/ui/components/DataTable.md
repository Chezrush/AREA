# DataTable

> Traduction. La référence est la [page anglaise](../../../en/ui/components/DataTable.md).

Des enregistrements comparés colonne par colonne.

## Utilisation

```tsx
<DataTable label={t('runs')} columns={columns} rows={rows} emptyLabel={t('runs.none')} />
```

## Props

- `label` : Nom du tableau.
- `columns` : `{ key, label, isSortable?, align? }` ; la première nomme la ligne.
- `rows` : `{ id, cells }`.
- `sort, onSortChange` : Le parent trie.
- `selection` : `{ selected, onChange, rowLabel, allLabel }` ajoute des cases.
- `isLoading, emptyLabel` : Squelette tant qu’il n’y a aucune ligne (les lignes rafraîchies restent), et texte sans ligne.

## Notes

La variante matrice et l’état d’erreur de la Passation ne sont pas écrits : afficher un Notice au-dessus.
