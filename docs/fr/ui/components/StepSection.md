# StepSection

> Traduction. La référence est la [page anglaise](../../../en/ui/components/StepSection.md).

Une partie numérotée d’une tâche faite dans l’ordre.

## Utilisation

```tsx
<StepSection number={1} title="Your accounts" state="done" stateLabel="done">…</StepSection>
```

## Props

- `number`, `title`, `children` : la partie.
- `state` : `done`, `current`, `error` ou `upcoming`.
- `stateLabel` : l’état en mots.

## Notes

La partie courante a `aria-current="step"` ; l’état n’est jamais porté par la seule couleur.

`separator` (« , » par défaut) est la ponctuation entre le titre et l’état, à la lecture ; elle vient des traductions.
