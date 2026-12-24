# RolloutSteps

> Traduction. La référence est la [page anglaise](../../../en/ui/components/RolloutSteps.md).

Des étapes successives, comme une activation progressive ou un incident.

## Utilisation

```tsx
<RolloutSteps label={t('release')} steps={steps} stateLabels={stateLabels} hasRails />
```

## Props

- `label` : nom de la liste.
- `steps` : `{ id, label, note, state, mark?, icon? }`, `state` vaut `done`, `current` ou `todo`.
- `stateLabels` : nom de chaque état.
- `hasRails` : traits entre les étapes.
- `title, children` : un titre au-dessus et une phrase sous les étapes, alors placées dans un encadré.

## Notes

Une étape faite montre une coche ; l’étape courante porte `aria-current="step"`.
