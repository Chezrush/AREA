# ScreenTitle (mobile)

The very large title of a screen.

## Usage

```tsx
<ScreenTitle size="xl">{t('home.allGood')}</ScreenTitle>
```

## Props

- `children`: a string.
- `size`: `xs` (title of a detail screen), `sm`, `md` (default), `lg`, `xl`.
- `color`.

## On mobile

A level 1 heading. It shrinks on narrow phones and for a long word, which is never cut in two. Its letters rise one after the other, unless motion is reduced; screen readers read the whole title at once.
