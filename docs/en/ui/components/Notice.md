# Notice

A message about the state of a page or of the product.

## Usage

```tsx
<Notice kind="warning" title={t('gmail.expiring')} />
```

## Props

- `title, body`: Message.
- `kind`: `info` (default), `warning`, `danger` (`role="alert"`), `maintenance`.
- `action`: A control under the text.
- `onDismiss, dismissLabel`: Makes it closable.

## Notes

Named Banner in some plans; Notice is the name of the handover.
