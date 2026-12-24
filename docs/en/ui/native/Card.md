# Card (mobile)

A surface that groups related content.

## Usage

```tsx
<Card variant="curacao" onPress={open} accessibilityLabel={name}>
  <Heading level={3}>{name}</Heading>
</Card>
```

## Props

- `variant`: `surface` (default), `soft` or a syrup.
- `isNested`: inside another card, smaller corners and padding.
- `onPress` with `accessibilityLabel`: the whole card is one button.

## On mobile

The text, titles and outlined buttons inside a syrup take its ink. Where the web takes `href`, this takes `onPress`. Web counterpart: [`Card`](../components/Card.md).
