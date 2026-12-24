# Toast (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Toast.md).

Un court message au-dessus de l'écran.

## Utilisation

```tsx
const toasts = createToasts();
<ToastRegion toasts={toasts} label={t('messages')} closeLabel={t('close')} />
toasts.show({ message: t('area.paused'), kind: 'success' });
```

## Props

- `createToasts()` : une fois, hors des composants ; `show({ message, kind?, action? })`.
- `ToastRegion` : `toasts`, `label`, `closeLabel`, `bottomOffset`.

## Sur mobile

Annoncé à son apparition. Trois au plus ; 5 secondes, sauf avec une action. Équivalent web : [`Toast`](../components/Toast.md).
