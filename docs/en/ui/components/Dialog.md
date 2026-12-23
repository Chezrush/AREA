# Dialog

A question or a short form over the page.

## Usage

```tsx
<Dialog isOpen={open} onOpenChange={setOpen} title={t('delete.title')} isDanger actions={actions} />
```

## Props

- `isOpen, onOpenChange`: The parent holds whether it is open.
- `title, icon, children`: Content.
- `actions`: The buttons.
- `size`: `sm` (default) or `md`.
- `isDanger`: `alertdialog`, not closed by a click outside.

## Notes

A sheet at the bottom under 640 px. Focus is trapped and returns to the trigger. Escape also closes a danger dialog.
