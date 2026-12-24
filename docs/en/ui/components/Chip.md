# Chip

A short tag: a category, a value, an address already typed.

## Usage

```tsx
<Chip label="Discord" />
```

## Props

- `label, icon`: Text and optional Lucide icon.
- `variant`: `solid` (default), `soft`, `bare`, `field` (a value typed in a field, with small corners).
- `tone`: A syrup colour, which turns the chip into a tag. It replaces the colours of the variant.
- `onRemove, removeLabel`: Adds a remove button; the label is required with it.
- `isLarge`: A taller chip.
- `href`: Makes the chip a link, such as to the AREA it names. Not with `onRemove`.

## Do

Keep the label to one or two words.

## Avoid

A chip as a main action.

## Difference from the handover

The selectable filter chip of the handover is not here: filters come with `SegmentedControl`. The remove button is drawn at 26 px, with a 44 px target. It also covers the "Badge" need.
