# StoreCard (mobile)

A template of the store.

## Usage

```tsx
<StoreCard color="litchi" title={name} subtitle={services} illustration={drops} onPress={open} />
```

## Props

- `title`, `subtitle`, `color`, `illustration` (decorative).
- `index`: place in the grid, so that cards arrive one after the other.
- Tile: `onPress`.
- Put forward: `badge` (`label`, `icon?`) and `action`.

## On mobile

Lay tiles in rows of two; each takes `flex: 1`. A card rises, its colour pours in and it gives under a touch; with reduced motion nothing moves. A long word makes the title smaller.
