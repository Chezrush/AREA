# Meter (mobile)

A quantity within a known range.

## Usage

```tsx
<Meter label={t('usage.runs')} value={62} />
```

## Props

- `label`, `value`, `max` (100), `valueLabel`: as on the web.
- `icon`, `tone` (`default`, `danger`), `isValueHidden` when the label says it all.

## On mobile

Announced as a progress bar with its value in words. The bar grows once, unless motion is reduced. Web counterpart: [`Meter`](../components/Meter.md).
