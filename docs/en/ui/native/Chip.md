# Chip (mobile)

A short tag: a category, a value, an address already typed.

## Usage

```tsx
<Chip label={tag} variant="soft" onRemove={remove} removeLabel={t('common.remove', { tag })} />
```

## Props

- `label`, `icon`.
- `variant`: `solid` (default), `soft`, `bare`.
- `tone`: a tag in a syrup.
- `onRemove`, `removeLabel`.

## On mobile

The remove button is 26 wide with a hit area of 48. Web counterpart: [`Chip`](../components/Chip.md).
