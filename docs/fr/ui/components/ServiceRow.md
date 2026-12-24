# ServiceRow

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ServiceRow.md).

Un service, à choisir ou à gérer.

## Utilisation

```tsx
<ServiceRow mark={drop} name={service.name} onPress={choose} />
```

## Props

- `mark, name, detail` : Contenu.
- `trailing` : Badge ou bouton ; un bouton garde son propre appui.
- `onPress, isDisabled` : Fait de toute la ligne un choix, avec un chevron.
- `href` : La ligne est un lien. `isOutlined` : Un contour arrondi autour de la ligne.

## Notes

Le catalogue vient du serveur : ne jamais l’écrire dans le client.
