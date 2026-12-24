# StepConnector (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/StepConnector.md).

Le col liquide qui relie deux étapes. Le placer exactement entre elles, sans espace.

## Utilisation

```tsx
<StepConnector isDone />
<StepConnector branch={t('condition.otherwise')} endLabel={t('chain.end')} />
```

## Props

- `branch`, `endLabel`, `isLive`, `isDone`, `isFromTrigger` : comme sur le web.

## Sur mobile

Il n’y a pas de `onInsert` : le builder n’existe que sur le web. Le point qui descend dans un col actif ne bouge pas quand les animations sont réduites. Équivalent web : [`StepConnector`](../components/StepConnector.md).

Quand son étape est atteinte, la couleur y descend en 900 ms.
