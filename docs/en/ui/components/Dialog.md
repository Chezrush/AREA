# Dialog

A question or a short form over the page.

## Usage

```tsx
<Dialog isOpen={open} onOpenChange={setOpen} title={t('delete.title')} isDanger actions={actions} />
```

## Props

- `isOpen, onOpenChange`: The parent holds whether it is open.
- `title, icon, children`: Content. The icon is drawn in a drop, grenadine for a danger.
- `actions`: The buttons.
- `color`: Colour of that drop when the default does not fit, such as curaçao for an invitation.
- `size`: `sm` (default, 560 px), `md` (600 px), `lg` (640 px), `xl` (720 px) or `xxl` (820 px).
- `isDanger`: `alertdialog`, not closed by a click outside.

## Notes

A sheet at the bottom under 640 px. Focus is trapped and returns to the trigger. Escape also closes a danger dialog.
