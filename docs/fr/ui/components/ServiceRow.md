# ServiceRow

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ServiceRow.md).

Un service, à choisir ou à gérer.

## Utilisation

```tsx
<ServiceRow mark={drop} name={service.name} onPress={choose} />
```

## Props

- `mark, name, detail` : Contenu.
- `trailing` : Badge ou bouton, hors du choix.
- `onPress, isDisabled` : Fait de la ligne un choix.

## Notes

Le catalogue vient du serveur : ne jamais l’écrire dans le client.
