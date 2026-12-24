# CopyField

A read only value with a button that copies it.

## Usage

```tsx
<CopyField label="Public link" value={link} copyLabel="Copy" copiedLabel="Copied" />
```

## Props

- `label`, `value`, `hint`.
- `copyLabel`, `copiedLabel`: The button before and after.

## Notes

The success is announced. The clipboard needs HTTPS or localhost.
