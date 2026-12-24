# ActionSheet (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ActionSheet.md).

Une confirmation à la forme de chaque plateforme.

## Utilisation

```tsx
<ActionSheet isOpen={isOpen} onOpenChange={setOpen} title={t('signOut.title')} message={t('signOut.message')}
  actions={[{ id: 'out', label: t('signOut.confirm'), isDanger: true, onPress: signOut }]}
  cancelLabel={t('cancel')} />
```

## Props

- `isOpen`, `onOpenChange`.
- `title` : la question (iOS ne l'écrit pas, elle est annoncée).
- `message`, `icon` (Android).
- `actions` : `{ id, label, onPress, isDanger? }` ; `cancelLabel`.

## Sur mobile

Une feuille d'actions en bas sur iOS, une boîte d'alerte Material sur Android. Chaque réponse la ferme d'abord.
