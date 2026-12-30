# Menu

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Menu.md).

Des commandes derrière un seul contrôle.

## Utilisation

```tsx
<Menu trigger={<ToolButton icon={Ellipsis} aria-label={t('actions')} />} items={items} onAction={run} />
```

## Props

- `trigger` : Nomme le menu.
- `items` : `{ id, label, icon?, isDanger?, isDisabled? }`.
- `onAction` : Reçoit l’identifiant.
- `groups` : `{ id, label, items }`, des commandes sous un titre, après `items`.

## Notes

Pour choisir une valeur, utiliser Select. Ajouté à l’inventaire.
