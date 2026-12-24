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

- `title, subtitle` : texte, ou un `Highlight` de ce texte.
- `leading, trailing` : Avant et après le texte ; un contrôle dans `trailing` garde son propre appui.
- `href` : Destination de toute la ligne, avec un chevron.
- `onPress` : fait de toute la ligne un bouton, pour un choix fait sur place.
- `List : label` : Nomme la liste.
- `List isBare` : Sans surface, seulement des lignes séparées, dans une carte ou un panneau.

## Notes

Pour comparer par colonnes, utiliser DataTable.
