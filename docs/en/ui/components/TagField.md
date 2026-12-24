# TagField

Several short values typed one after the other, such as e-mail addresses.

## Usage

```tsx
<TagField label={t('emails')} type="email" values={emails} onChange={setEmails} removeLabel={(value) => t('remove', { value })} />
```

## Props

- `label, hint, error`.
- `values, onChange`: The values, controlled.
- `removeLabel`: Names the remove button of one value.
- `placeholder, type ('text' | 'email'), isDisabled`.

## Notes

Enter, a comma, a semicolon or leaving the field adds what is typed; a value is never added twice. Backspace on an empty input removes the last one. Validating the values is the caller’s job, through `error`.
