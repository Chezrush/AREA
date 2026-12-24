# IconPicker

One icon among a few, such as the icon of a new link.

## Usage

```tsx
<IconPicker label={t('icon')} choices={choices} value={icon} onChange={setIcon} />
```

## Props

- `label, hint?, error?`.
- `choices`: `{ id, label, icon }`.
- `value, defaultValue, onChange, isDisabled`.

## Notes

A radio group: arrows move between the icons.
