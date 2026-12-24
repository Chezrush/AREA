# FormMessage (mobile)

The result of sending a whole form.

## Usage

```tsx
<FormMessage>{t('login.wrong')}</FormMessage>
```

## Props

- `children`: the message.
- `kind`: `error` (default) or `success`.

## On mobile

Announced when it appears: live region on Android, announcement on iOS. Web counterpart: [`FormMessage`](../components/FormMessage.md).
