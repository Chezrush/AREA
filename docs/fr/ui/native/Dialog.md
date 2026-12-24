# Dialog (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Dialog.md).

Une question ou un court formulaire au-dessus de l'écran.

## Utilisation

```tsx
<Dialog isOpen={isOpen} onOpenChange={setOpen} title={t('delete.title')}
  actions={<DialogButton label={t('cancel')} onPress={close} />}>
  <Text>{t('delete.body')}</Text>
</Dialog>
```

## Props

- `isOpen`, `onOpenChange`, `title`, `icon`, `children`.
- `actions` : des `DialogButton` (`label`, `onPress`, `isStrong`) ou `Button`.
- `size` : `sm` (défaut), `md`.
- `isDanger` : un `alertdialog`, qu'un appui à côté ne ferme pas.

## Sur mobile

Android suit Material (icône centrée, titre simple) ; iOS garde la goutte et le titre affiche. Le bouton retour la ferme. Équivalent web : [`Dialog`](../components/Dialog.md).
