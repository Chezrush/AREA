# AppBar (mobile)

The top of a screen reached from another.

## Usage

```tsx
<AppBar onBack={goBack} backLabel={t('back.areas')} center={badge} trailing={toggle} />
```

## Props

- `onBack`, `backLabel`, `backIcon`: `back` (default) or `close`.
- `center`, `trailing`: a badge, a switch.
- `color`: the ink of the bare arrow (Android). By default the ink of the colour behind the bar.

## On mobile

iOS draws a chevron in a dark drop, Android a bare arrow; both targets are 48.
