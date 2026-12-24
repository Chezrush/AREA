# FormMessage

The result of sending a whole form.

## Usage

```tsx
<FormMessage kind="error">{t('signin.failed')}</FormMessage>
```

## Props

- `children`: The message.
- `kind`: `error` (default, `role="alert"`) or `success` (`role="status"`).

## Notes

An error on one field goes under that field, with its `error` prop.
