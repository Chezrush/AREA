# RunTimeline

> Traduction. La référence est la [page anglaise](../../../en/ui/components/RunTimeline.md).

Ce qui s’est passé pendant une exécution, étape par étape.

## Utilisation

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label` : Nomme la liste.
- `steps` : `{ id, title, state, stateLabel, time?, detail? }`.

## Notes

Ne jamais mettre de jeton ni de secret dans `detail`.
