# SegmentedControl (mobile)

A short row of filters or of exclusive choices.

## Usage

```tsx
<SegmentedControl label={t('history.filter')} options={filters} selected={selected} onChange={setSelected} />
```

## Props

- `label`, `isLabelVisible`, `options` (`id`, `label`, `icon`, `count`).
- `selected`, `onChange`, `isMultiple`.

## On mobile

Exclusive segments are radios; with `isMultiple` they are toggle buttons. Web counterpart: [`SegmentedControl`](../components/SegmentedControl.md).
