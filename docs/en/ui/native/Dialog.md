# Dialog (mobile)

A question or a short form over the screen.

## Usage

```tsx
<Dialog isOpen={isOpen} onOpenChange={setOpen} title={t('delete.title')}
  actions={<DialogButton label={t('cancel')} onPress={close} />}>
  <Text>{t('delete.body')}</Text>
</Dialog>
```

## Props

- `isOpen`, `onOpenChange`, `title`, `icon`, `children`.
- `actions`: `DialogButton` (`label`, `onPress`, `isStrong`) or `Button`.
- `size`: `sm` (default), `md`.
- `isDanger`: an `alertdialog`, not closed by a press outside.

## On mobile

Android follows Material (centred icon, plain title); iOS keeps the drop and the poster title. The back button closes it. Web counterpart: [`Dialog`](../components/Dialog.md).
