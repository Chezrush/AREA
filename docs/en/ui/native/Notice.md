# Notice (mobile)

A message about the state of a screen or of the product.

## Usage

```tsx
<Notice kind="warning" icon={WifiOff} title={t('offline.title')} body={t('offline.body')} action={retry} />
```

## Props

- `title`, `body`, `action` (under the text).
- `kind`: `info` (default), `warning`, `danger` (an alert), `maintenance`.
- `icon`: replaces the one of the kind.
- `onDismiss` with `dismissLabel`.

## On mobile

The offline banner of the home screen is a `warning` Notice. Web counterpart: [`Notice`](../components/Notice.md).
