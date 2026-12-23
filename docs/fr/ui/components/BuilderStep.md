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
- `isSelected, isLive` : États.
- `onPress` : Sélectionne l’étape.
- `tools` : ToolButtons en dessous.
- `EmptyStep : label, onPress` : Place d’une étape pas encore choisie.

## Notes

Appelé StepCard dans certains plans. La navigation aux flèches entre étapes revient au builder dans `web/`, pas à cette carte. L’état « glissé » n’est pas écrit.
