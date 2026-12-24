# ReviewCard

A step waiting for an approval, with what it will send.

## Usage

```tsx
<ReviewCard title="…" mark={…} subtitle="…" expiry={…} contentLabel="…" actions={…}>…</ReviewCard>
```

## Props

- `title`, `mark`, `subtitle`, `level`.
- `expiry`: `{ label, remaining, percent, hint }`.
- `contentLabel`, `children`: What will be sent, or its fields.
- `actions`, `isEditing`.

## Notes

The time left is written and exposed as a meter.
