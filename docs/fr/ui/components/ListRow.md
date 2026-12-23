# ListRow

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ListRow.md).

Une ligne d’une `List`.

## Utilisation

```tsx
<List label={t('members')}>
  <ListRow title={name} subtitle={role} trailing={<Switch label={label} />} />
</List>
```

## Props

- `title, subtitle` : Texte.
- `leading, trailing` : Avant et après le texte ; `trailing` reste hors du lien.
- `href` : Destination du texte.
- `List : label` : Nomme la liste.

## Notes

Pour comparer par colonnes, utiliser DataTable.
