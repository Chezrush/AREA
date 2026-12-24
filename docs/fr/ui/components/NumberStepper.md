# NumberStepper

> Traduction. La référence est la [page anglaise](../../../en/ui/components/NumberStepper.md).

Un petit entier modifié pas à pas, ou saisi.

## Utilisation

```tsx
<NumberStepper aria-labelledby={id} value={days} onChange={setDays} minValue={7} maxValue={365}
  unit={t('days')} decrementLabel={t('less')} incrementLabel={t('more')} />
```

## Props

- `aria-labelledby`, `aria-describedby?`.
- `value, onChange, minValue, maxValue`.
- `unit?, decrementLabel, incrementLabel, isDisabled?`.

## Notes

Mettre l’unité dans le titre ou la description : l’unité affichée est masquée aux lecteurs d’écran.
