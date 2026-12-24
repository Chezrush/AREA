# Toast

A short message after an action.

## Usage

```tsx
const toasts = createToasts();
<ToastRegion toasts={toasts} label={t('notifications')} closeLabel={t('close')} />
toasts.show({ message: t('area.deleted'), kind: 'success' });
```

## Props

- `createToasts()`: Creates the queue, once.
- `show({ message, kind?, action? })`: 5 seconds; with an action it stays.
- `ToastRegion: toasts, label, closeLabel`: Where they appear.

## Notes

Built on the `UNSTABLE_Toast` API of React Aria: a version change may need work, limited to `Toast.tsx`. A toast with an action stays, so that it is never missed. Under 768 px they appear above the dock of SideNav.
