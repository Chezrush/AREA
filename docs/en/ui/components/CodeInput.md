# CodeInput

A short code of digits, one box each. A whole code can be pasted.

## Usage

```tsx
<CodeInput label={t('code')} digitLabel={(index) => t('digit', { index })} value={code} onChange={setCode} />
```

## Props

- `label`, `digitLabel(index)`.
- `value, onChange`, `length` (6).
- `error?, isDisabled?`.

## Notes

The first box offers the one time code of the device.
