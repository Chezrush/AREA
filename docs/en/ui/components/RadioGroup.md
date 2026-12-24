# RadioGroup

One choice among a few that are all visible.

## Usage

```tsx
<RadioGroup label={t('notify')} options={options} defaultValue="failures" />
```

## Props

- `label, hint, error`: Visible label, help under the control, and error message. The field is invalid while `error` is set.
- `options`: `{ id, label, description?, isDisabled? }`. With a description, each choice is a row of its own and the chosen one is framed.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `name`: Name in a form.
- `isDisabled, isRequired`: States.

## Notes

Arrow keys move between the choices.
