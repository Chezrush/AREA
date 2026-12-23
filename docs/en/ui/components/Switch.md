# Switch

An immediate on or off.

## Usage

```tsx
<Switch label={t('areas.enable', { name })} isSelected={enabled} onChange={toggle} />
```

## Props

- `label`: Says what is switched.
- `showLabel`: Writes the label next to the control.
- `isSelected, defaultSelected, onChange, isDisabled`: Value and state.

## Notes

Ink when on, never the accent: the accent is kept for activity. The loading and error states of the handover are not built.
