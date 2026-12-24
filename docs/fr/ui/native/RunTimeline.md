# RunTimeline (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/RunTimeline.md).

Ce qui s’est passé pendant une exécution, étape par étape.

## Utilisation

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label`, `steps` : comme sur le web.
- `panelsLabel` (par étape, mobile seulement) : replie les panneaux sous un bouton de ce nom.

## Sur mobile

Les valeurs sont écrites les unes sous les autres. L’état est une icône et un mot. Équivalent web : [`RunTimeline`](../components/RunTimeline.md).
