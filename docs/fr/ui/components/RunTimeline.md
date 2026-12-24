# RunTimeline

> Traduction. La référence est la [page anglaise](../../../en/ui/components/RunTimeline.md).

Ce qui s’est passé pendant une exécution, étape par étape.

## Utilisation

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label` : Nomme la liste.
- `steps` : `{ id, title, state, stateLabel, mark?, subtitle?, time?, attempts?, panels?, detail?, note? }`.
  - `mark` : ServiceDrop de taille `md`.
  - `panels` : `{ title, rows }`, par exemple ce que l’étape a reçu et produit.
  - `note` : Une ligne sous la carte, par exemple la branche non empruntée.
- L’état d’exécution `skipped` a sa propre icône en pointillés.

## Notes

Chaque étape est une carte. Le col sous elle devient pistache quand l’étape a réussi. Ne jamais mettre de jeton ni de secret dans `detail` ni `panels`.
