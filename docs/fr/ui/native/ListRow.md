# ListRow (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ListRow.md).

Des lignes regroupées sur une surface.

## Utilisation

```tsx
<List title={t('connected')}>
  <ListRow leading={drop} title="GitHub" subtitle={account} onPress={open} />
</List>
```

## Props

- `List` : `children`, `label`, `title` (titre de section au-dessus du groupe), `isBare` (sans surface, états calmes écrits sans pastille : la liste d’une `Sheet` ou d’une `Card`).
- `ListRow` : `title`, `subtitle`, `leading`, `value`, `count` (un nombre à traiter), `trailing`, `onPress`, `hasChevron` (`false` retire le chevron iOS quand `trailing` termine déjà la ligne).

## Sur mobile

Un chevron sur iOS seulement. Un contrôle dans `trailing` reste hors de la cible de la ligne. Équivalent web : [`ListRow`](../components/ListRow.md).
