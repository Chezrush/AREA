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
- `icon`: Decorative icon before the value.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `name`: Name in a form.
- `isDisabled, isRequired`: States.
- `isLabelVisible` (default `true`): Hides the label, which still names the control. `isLabelInline`: The label beside the control.
- `options[].lang`: Language of a label that is not in the language of the page.
- `groups`: `{ id, label, options }`, after `options`. The chosen value is written `group · option`.
- `requiredLabel`: Read with the field, such as "Required": a button cannot be marked as required.

## Notes

Use a RadioGroup for two to four choices, a Combobox for a long list.
