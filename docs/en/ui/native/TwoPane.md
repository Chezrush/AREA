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

Side by side from 700 dp (tablet) of its own width, the window until it is measured; a phone, a folded or a split screen shows one.
