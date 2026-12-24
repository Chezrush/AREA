# LiveRun (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/LiveRun.md).

Une exécution suivie en direct : une chaîne géante dans la couleur de l’AREA qui glisse jusqu’à l’étape en cours, ses étapes dessous.

## Utilisation

```tsx
<LiveRun title={area.name} meta={meta} header={header} chain={{ steps, summary, activeIndex }}>
  <StepList label={t('run.steps')} steps={runSteps} />
</LiveRun>
```

## Props

- `title`, `meta`, `tone`.
- `header` : bouton retour, StatusBadge, Switch.
- `chain` : les props d’un FlowChain sans `size` ni `tone`.
- `children` : un StepList ou un RunTimeline.
- `topInset` : la place de la barre d’état.

## Sur mobile

À placer dans une vue défilante. Avec les animations réduites la chaîne saute à l’étape en cours.

La chaîne est centrée dans la largeur du composant, par exemple un panneau de tablette.
