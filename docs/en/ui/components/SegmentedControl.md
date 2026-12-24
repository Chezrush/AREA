# SegmentedControl

A short row of filters or of exclusive choices.

## Usage

```tsx
<SegmentedControl label={t('filter')} options={options} selected={filter} onChange={setFilter} />
```

## Props

- `label`: Names the group.
- `isLabelVisible`: Writes the label above the segments. Hidden by default.
- `options`: `{ id, label, icon?, count? }`.
- `selected, onChange`: Chosen ids.
- `isMultiple`: Several at once (`aria-pressed`); otherwise radios, one always chosen.

## Notes

Five segments at most.
