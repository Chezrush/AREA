# Combobox

A single choice in a list filtered by typing.

## Usage

```tsx
<Combobox label={t('service')} openLabel={t('service.show')} emptyLabel={t('service.none')} options={services} />
```

## Props

- `label, hint, error`: Visible label, help under the control, and error message. The field is invalid while `error` is set.
- `options`: `{ id, label, isDisabled? }`.
- `openLabel, emptyLabel`: Name of the open button, and text when nothing matches.
- `placeholder`: Example text.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `isDisabled, isRequired`: States.

## Notes

Added to the handover inventory: long lists of services and members need it.
