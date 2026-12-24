# Toast

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Toast.md).

Un court message après une action.

## Utilisation

```tsx
const toasts = createToasts();
<ToastRegion toasts={toasts} label={t('notifications')} closeLabel={t('close')} />
toasts.show({ message: t('area.deleted'), kind: 'success' });
```

## Props

- `createToasts()` : Crée la file, une fois.
- `show({ message, kind?, action? })` : 5 secondes ; avec une action, il reste.
- `ToastRegion : toasts, label, closeLabel` : Où ils apparaissent.

## Notes

Bâti sur l’API `UNSTABLE_Toast` de React Aria : un changement de version peut demander un travail, limité à `Toast.tsx`. Un toast avec action reste, pour ne pas être manqué. Sous 768 px ils apparaissent au-dessus du dock de SideNav.
