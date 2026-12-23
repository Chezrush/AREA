# Checkbox

A box that is ticked or not, with its label.

## Usage

```tsx
<Checkbox label={t('signin.remember')} onChange={setRemember} />
```

## Props

- `label`: Visible label.
- `error`: What is wrong; the box is invalid while it is set.
- `isSelected, defaultSelected, onChange`: Value.
- `isIndeterminate`: Some of a group are ticked.
- `isDisabled, isRequired, name, value`: As on an input.

## Notes

For an immediate on or off, use Switch.
