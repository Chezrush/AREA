# Chip

A short tag: a category, a value, an address already typed.

## Usage

```tsx
<Chip label="Discord" />
```

## Props

- `label, icon`: Text and optional Lucide icon.
- `variant`: `solid` (default), `soft`, `bare`.
- `onRemove, removeLabel`: Adds a remove button; the label is required with it.

## Do

Keep the label to one or two words.

## Avoid

A chip as a main action.

## Difference from the handover

The selectable filter chip of the handover is not here: filters come with `SegmentedControl`. The remove button is 32 px, under the 44 px target. It also covers the "Badge" need.
