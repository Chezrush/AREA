# Select

A single choice in a list that opens.

## Usage

```tsx
<Select label={t('language')} placeholder={t('choose')} options={languages} value={lang} onChange={setLang} />
```

## Props

- `label, hint, error`: Visible label, help under the control, and error message. The field is invalid while `error` is set.
- `options`: `{ id, label, isDisabled? }`.
- `placeholder`: Shown while nothing is chosen.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `name`: Name in a form.
- `isDisabled, isRequired`: States.

## Notes

Use a RadioGroup for two to four choices, a Combobox for a long list.
