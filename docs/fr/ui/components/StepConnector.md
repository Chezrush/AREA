# StepConnector

> Traduction. La référence est la [page anglaise](../../../en/ui/components/StepConnector.md).

Le col liquide entre deux étapes : elles se lisent comme une seule matière.

## Utilisation

```tsx
<StepConnector onInsert={insert} insertLabel={t('builder.insert')} />
```

## Props

- `branch` : Mot de la branche qui commence.
- `onInsert, insertLabel` : Bouton d’insertion.
- `isLive` : L’exécution passe ici.
- `isDone` : L’exécution est passée.
- `isFromTrigger` : Il pend sous le déclencheur et prend sa couleur.
- `isShort` : un col plus court, comme au-dessus du bouton qui ajoute une étape.
- `endLabel` : Fin de la chaîne, une goutte et ce mot.

## Notes

Le placer directement entre deux étapes, sans aucun espace. Le coude entre les deux branches d’une condition est dessiné par BuilderCanvas.
