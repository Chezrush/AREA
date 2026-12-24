# NumberStepper

A small whole number changed one step at a time, or typed.

## Usage

```tsx
<NumberStepper aria-labelledby={id} value={days} onChange={setDays} minValue={7} maxValue={365}
  unit={t('days')} decrementLabel={t('less')} incrementLabel={t('more')} />
```

## Props

- `aria-labelledby`, `aria-describedby?`.
- `value, onChange, minValue, maxValue`.
- `unit?, decrementLabel, incrementLabel, isDisabled?`.

## Notes

Include the unit in the title or description: the written unit is hidden from screen readers.
