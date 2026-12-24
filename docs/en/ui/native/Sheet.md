# Sheet (mobile)

A panel that comes from the bottom.

## Usage

```tsx
<Sheet isOpen={isOpen} onOpenChange={setOpen} title={t('spaces')} closeLabel={t('close')}>{rows}</Sheet>
```

## Props

- `isOpen`, `onOpenChange`, `title`, `closeLabel`, `children`.
- `size`: `auto` (default), `full`.
- `header`: replaces the visible title, which still names the sheet.
- `preview`: above the title, which is then set larger.

## On mobile

The handle is the close button; the back button, the escape gesture and a press outside also close it. Web counterpart: [`Sheet`](../components/Sheet.md).
