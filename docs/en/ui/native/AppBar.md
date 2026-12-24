# AppBar (mobile)

The top of a screen reached from another.

## Usage

```tsx
<AppBar onBack={goBack} backLabel={t('back.areas')} center={badge} trailing={toggle} />
```

## Props

- `onBack`, `backLabel`, `backIcon`: `back` (default) or `close`.
- `center`, `trailing`: a badge, a switch.
- `color`: the ink of a coloured header (Android).

## On mobile

iOS draws a chevron in a dark drop, Android a bare arrow; both targets are 48.
