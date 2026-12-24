# ReviewCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ReviewCard.md).

Une étape en attente d’approbation, avec ce qu’elle enverra.

## Utilisation

```tsx
<ReviewCard title="…" mark={…} subtitle="…" expiry={…} contentLabel="…" actions={…}>…</ReviewCard>
```

## Props

- `title`, `mark`, `subtitle`, `level`.
- `expiry` : `{ label, remaining, percent, hint }`.
- `contentLabel`, `children` : ce qui sera envoyé, ou ses champs.
- `actions`, `isEditing`.

## Notes

Le temps restant est écrit et exposé comme une jauge.
