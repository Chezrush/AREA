# Meter

A quantity within a known range.

## Usage

```tsx
<Meter label={t('quota')} value={3} max={5} />
```

## Props

- `label`: Name.
- `value, max`: `max` is 100 by default.
- `valueLabel`: Replaces the percentage.
- `isLabelHidden, isValueHidden`: keep the label for assistive technologies only; leave the value unwritten.
- `layout`: `inline` is a short bar with its value beside it, such as in a table cell.
- `dangerFrom, dangerLabel`: from this value the bar turns red, and the label is read after the value.

## Notes

For a wait, use Spinner or Skeleton.
