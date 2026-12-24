# ValuePill

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ValuePill.md).

Une valeur issue d’une étape précédente, affichée par son nom.

## Utilisation

```tsx
<ValuePill label={t('keys.subject')} mark={drop} onPress={change} />
```

## Props

- `label` : Nom lisible.
- `mark` : Petit ServiceDrop, dessiné comme une vignette neutre dans la pastille.
- `size` : `inline` (défaut) dans un texte, `pick` dans une liste de valeurs à choisir.
- `error, errorLabel` : La référence est rompue.
- `onPress` : En fait un bouton.
- `href` : La pastille est un lien, par exemple un AREA qui dépend d’un service.

## Notes

Il ne fait qu’afficher : la substitution des `{{ … }}` est faite par le serveur.
