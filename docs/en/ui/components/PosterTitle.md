# PosterTitle

A poster title whose letters rise one after the other.

## Usage

```tsx
<PosterTitle size="hero">My services</PosterTitle>
```

## Props

- `children`: The title. A line break starts a new line.
- `level`: 1 (default), 2 or 3.
- `size`: `giant` (sign in pages), `hero` (default) or `page`.
- `size="auth"`: The very large title of the sign-in pages.

## Notes

Assistive technologies read the whole title once. The letters stay still under reduced motion.
