# ActionSheet (mobile)

A confirmation in the shape of each platform.

## Usage

```tsx
<ActionSheet isOpen={isOpen} onOpenChange={setOpen} title={t('signOut.title')} message={t('signOut.message')}
  actions={[{ id: 'out', label: t('signOut.confirm'), isDanger: true, onPress: signOut }]}
  cancelLabel={t('cancel')} />
```

## Props

- `isOpen`, `onOpenChange`.
- `title`: the question (iOS does not write it, it is announced).
- `message`, `icon` (Android).
- `actions`: `{ id, label, onPress, isDanger? }`; `cancelLabel`.

## On mobile

An action sheet at the bottom on iOS, a Material alert dialog on Android. Every answer closes it first.
