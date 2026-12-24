# Toast (mobile)

A short message over the screen.

## Usage

```tsx
const toasts = createToasts();
<ToastRegion toasts={toasts} label={t('messages')} closeLabel={t('close')} />
toasts.show({ message: t('area.paused'), kind: 'success' });
```

## Props

- `createToasts()`: once, outside components; `show({ message, kind?, action? })`.
- `ToastRegion`: `toasts`, `label`, `closeLabel`, `bottomOffset`.

## On mobile

Announced when it appears. Three at most; 5 seconds, unless it has an action. Web counterpart: [`Toast`](../components/Toast.md).
