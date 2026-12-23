# FlowChain

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FlowChain.md).

Les services d’un AREA dans l’ordre.

## Utilisation

```tsx
<FlowChain steps={steps} summary={t('flow.summary')} activeIndex={running} />
```

## Props

- `steps` : `{ id, mark, color? }`.
- `summary` : La chaîne en mots.
- `activeIndex` : Étape en cours.

## Notes

Les animations de chute et de coulure de la Passation ne sont pas écrites.
