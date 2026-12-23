# Sheet

A panel that comes from the bottom.

## Usage

```tsx
<Sheet isOpen={open} onOpenChange={setOpen} title={t('filters')} closeLabel={t('close')}>…</Sheet>
```

## Props

- `isOpen, onOpenChange`: The parent holds whether it is open.
- `title, closeLabel, children`: Content.
- `size`: `auto` (default) or `full` screen.

## Notes

The detents and the drag of the handover are native behaviours, not built on the web.
