# HeroPanel (mobile)

A screen about one thing: its colour on top, what can be done below.

## Usage

```tsx
<HeroPanel color="mandarine" header={header}>
  <Button label={t('live.follow')} isFullWidth />
</HeroPanel>
```

## Props

- `color`: a syrup.
- `header`: on the colour; its text takes the ink of the syrup. It scrolls by itself above 55 % of the screen.
- `children`: in the rounded panel, which scrolls.
- `topInset`, `bottomInset`: room of the system bars.
- `sideInset`: room of a notch on the side, when the phone lies down.
- `refreshControl`: a `RefreshControl`, to pull the panel.

## On mobile

Used by the server check, the detail of an AREA, the live run and a store template.
