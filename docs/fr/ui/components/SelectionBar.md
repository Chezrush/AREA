# SelectionBar

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SelectionBar.md).

Les actions sur les lignes cochées d’une liste.

## Utilisation

```tsx
<SelectionBar countLabel={count} clearLabel={t('clear')} onClear={clear} actions={retry} />
```

## Props

- `countLabel, detail?`.
- `clearLabel, onClear`.
- `actions` : des Button.

## Notes

Reste collée en bas de la liste. Ne l’afficher que si quelque chose est coché.
