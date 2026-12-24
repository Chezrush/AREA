# TemplateCard

A ready made AREA of the store, as a poster.

## Usage

```tsx
<TemplateCard name="Never miss a live" tone="mandarine" href="/store/1" chain={<FlowChain … />} />
```

## Props

- `name`, `href`, `overline`, `description`, `level`: Text and destination.
- `chain`: A FlowChain.
- `badges`: StatusBadges.
- `tone`: Its syrup. Muted without it.
- `size`: `md` (default) or `lg`, a larger name.

## Notes

A linked card holds no other control. Say in text why a muted template cannot be installed.
