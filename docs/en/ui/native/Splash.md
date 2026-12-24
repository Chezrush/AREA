# Splash (mobile)

The opening of the app: a drop falls and writes AREA. 2.8 s at first launch; later only the first A tilts, 0.9 s.

## Usage

```tsx
<Splash label="AREA" isShort={hasOpenedBefore} onDone={showApp} />
```

## Props

- `label`: the name read by screen readers.
- `isShort`: later launches.
- `onDone`: show the app.

## On mobile

It fills its parent. With reduced motion the word is already written and `onDone` comes after 1.2 s. The native launch screen of the system (before JavaScript) is configured in the app, not here.
