# InspectorPanel

The settings of the selected step: a side panel, a bottom sheet under 900 px.

## Usage

```tsx
<InspectorPanel title="Condition" onClose={close} closeLabel="Close">…</InspectorPanel>
```

## Props

- `title`, `subtitle`, `mark`, `children`.
- `onClose` with `closeLabel`.
- `onBack` with `backLabel`: An arrow back to the previous screen of the panel.

## Notes

It is not a modal: the chain stays usable. Move the focus to it when a step is chosen with the keyboard.
