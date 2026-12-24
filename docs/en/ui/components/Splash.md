# Splash

The screen of the launch and of the first loading.

## Usage

```tsx
<Splash label="AREA, loading" onDone={showApp} />
```

## Props

- `label`: Announced.
- `onDone`: Plays the launch to its end, then is called.

## Notes

The launch ends on two waves of colour, then one of the colour of the page, so the first screen follows without a cut. With reduced motion the logo is still and `onDone` comes after 1.2 s.
