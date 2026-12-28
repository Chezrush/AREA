# ServiceCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ServiceCard.md).

Un service : le compte lié, ce qu’il permet et ses actions.

## Utilisation

```tsx
<ServiceCard name="GitHub" mark={<ServiceDrop … />} account="lea">…</ServiceCard>
```

## Props

- `name`, `mark`, `account`, `detail`, `status` : l’en-tête.
- `children` : des PointList, les puces des AREA qui en dépendent.
- `actions` : les boutons, gardés en bas.
- `level` : niveau du titre, 3 par défaut.

## Notes

C’est un article nommé par le service. Disposez-en plusieurs avec CardGrid.

`separator` (« · » par défaut) est la ponctuation entre le compte et le détail ; elle vient des traductions.
