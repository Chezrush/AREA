# TextField

A labelled text input, of one line or several.

## Usage

```tsx
<TextField label={t('account.email')} type="email" error={emailError} />
```

## Props

- `label, hint, error`: Visible label, help under the control, and error message. The field is invalid while `error` is set.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `placeholder, icon, action`: Example text, decorative icon before, control after.
- `isLabelHidden`: Keeps the label for assistive technologies only, when a title beside the field names it.
- `labelAction`: A control at the end of the label line, such as a ToolButton that inserts a value.
- `isMultiline`: Renders a text area.
- `type, name, autoComplete, isReadOnly, onBlur`: As on an input.
- `isDisabled, isRequired`: States.
- `inputRef`: The field itself, such as to move the focus there. `inputMode`: The keyboard of a phone.

## Notes

Write the error as what to do, such as "Add an @ and a domain". A placeholder never replaces the label. A field in error shakes once, unless motion is reduced.
