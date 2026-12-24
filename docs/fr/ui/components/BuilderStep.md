# BuilderStep

> Traduction. La référence est la [page anglaise](../../../en/ui/components/BuilderStep.md).

Un déclencheur, une condition ou une réaction dans le builder.

## Utilisation

```tsx
<BuilderStep mark={drop} title={step.title} isSelected={selected} onPress={select} />
```

## Props

- `mark, title, subtitle, status` : Contenu.
- `error` : Ce qui ne va pas.
- `isTrigger` : L’étape qui démarre l’AREA, en mandarine.
- `isNew` : L’étape vient d’être ajoutée et apparaît en rebondissant.
- `isSelected, isLive` : États.
- `onPress` : Sélectionne l’étape.
- `tools` : ToolButtons en dessous ; le dernier est placé à la fin.
- `EmptyStep : label, description?, icon?, mark?, onPress?` : Place d’une étape pas encore choisie. `mark` remplace l’icône, par exemple par une goutte pâle. Sans `onPress`, ce n’est qu’une indication.

## Notes

Passer un ServiceDrop de taille `lg`. Placer un StepConnector entre deux étapes, sans aucun espace. Sur une étape, le badge d’état est affiché sans son fond.

Appelé StepCard dans certains plans. La navigation aux flèches entre étapes revient au builder dans `web/`, pas à cette carte. L’état « glissé » n’est pas écrit.
