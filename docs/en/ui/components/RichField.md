# RichField

A text field that also holds values taken from earlier steps, each shown as a `ValuePill`.

## Usage

```tsx
<RichField label={t('message')} value={parts} onChange={setParts} references={values} missingLabel={t('missingValue')} ref={field} isMultiline />
```

## Props

- `label, hint, error`: Visible label, help under the control, and error message.
- `value, onChange`: An array of parts, each a string or `{ ref }`. Controlled only.
- `references`: `{ [id]: { label, mark?, error? } }`, how each reference is shown.
- `missingLabel`: Read after a pill whose reference is unknown or in error.
- `ref`: Gives `insert(id)`, which puts a value at the caret.
- `labelAction`: A control at the end of the label line, such as "Insert a value".
- `placeholder, isMultiline, isDisabled`.

## Notes

A pill is one character for the keyboard: Backspace removes it whole. Paste and drop never bring markup in (drop is ignored). The value is data: nothing in it is evaluated. Editing relies on `contenteditable`, so it has to be checked in real browsers and with a screen reader; the unit tests run in jsdom.
