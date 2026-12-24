# TwoPane (mobile)

A list and the detail of one of its items.

## Usage

```tsx
<TwoPane list={areas} detail={detail} isDetailShown={selected !== undefined} />
```

## Props

- `list`, `detail`.
- `isDetailShown`: which one a narrow screen shows.

## On mobile

Side by side from 700 dp (tablet); a phone or a folded screen shows one.
