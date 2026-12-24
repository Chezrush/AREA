# SpaceSwitcher

Says in which space one works and changes it.

## Usage

```tsx
<SpaceSwitcher label="Change space" spaces={spaces} current="me" onSelect={go} personalLabel="Personal" teamsLabel="Teams" />
```

## Props

- `label`, `spaces`, `current`, `onSelect`. A space may give a `summary`, written on the button instead of its `detail`.
- `personalLabel`, `teamsLabel`.
- `createLabel` with `onCreate`.
- `isCompact`: A pill for a top bar.
- `isAdaptive`: Follows the SideNav that holds it: card, avatar alone on the rail, pill on a phone.

## Notes

A menu with one checked space per group.

`separator` (":" by default) is the punctuation between the label and the name of the space, as read aloud; set it from the translations.
