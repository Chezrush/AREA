# Button (mobile)

The main control for an action, or for a navigation that must stand out.

## Usage

```tsx
<Button label={t('areas.create')} icon={Plus} onPress={create} />
```

## Props

- `label`: visible text.
- `detail`: a lighter precision after the label.
- `aria-label`: the name read instead of the label, when several buttons have the same one. It holds the label.
- `variant`: `primary` (default), `ink`, `line`, `soft`, `danger`, `cassis` (dark in both themes).
- `size`: `md` (default, 60) or `sm` (46, 48 on Android).
- `icon`, `iconPosition`, `isFullWidth`.
- `leading`: a mark before the label, such as a ServiceDrop.
- `href`: opens an address, announced as a link.
- `onPress`, `isDisabled`, `isPending`, `pendingLabel` (required with `isPending`).
- `accessibilityHint`: why the button cannot be used.

## On mobile

A pending button fades to 80 %, so that its progress text stays readable.

No `type`: React Native has no forms. `accessibilityHint` replaces `aria-describedby`. On a coloured surface (`InkContext`), `ink` and `line` buttons take its writing, so a call to action on a syrup is cassis in both themes. Web counterpart: [`Button`](../components/Button.md).
