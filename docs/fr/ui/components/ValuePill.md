# ValuePill

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ValuePill.md).

Une valeur issue d’une étape précédente, affichée par son nom.

## Utilisation

```tsx
<ValuePill label={t('keys.subject')} mark={drop} onPress={change} />
```

## Props

- `label` : Nom lisible.
- `mark` : Petit ServiceDrop.
- `error, errorLabel` : La référence est rompue.
- `onPress` : En fait un bouton.

## Notes

Il ne fait qu’afficher : la substitution des `{{ … }}` est faite par le serveur.
