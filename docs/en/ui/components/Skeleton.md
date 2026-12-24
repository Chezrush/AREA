# Skeleton

The shape of content that is loading.

## Usage

```tsx
<div aria-busy={isLoading}>{isLoading ? <Skeleton rows={3} height="row" /> : list}</div>
```

## Props

- `rows`: Number of blocks, 1 by default.
- `height`: `text` (default), `row`, `card`.

## Do

Put `aria-busy` on the loading region.

## Avoid

A skeleton for a short action (use `Spinner`).

## Difference from the handover

`height` is one of three named heights rather than a free value, and the blocks pulse instead of the shimmer.
