# AreaCard

One AREA in a list.

## Usage

```tsx
<AreaCard name={area.name} href={`/areas/${area.id}`} chain={<FlowChain … />} />
```

## Props

- `name, href`: Title and its link.
- `chain`: A FlowChain.
- `status, meta`: StatusBadge and last run.
- `actions`: Switch or Menu.
- `isPaused`: Greys the name; add a status in words too.

## Notes

The title is an `h3`: use it under an `h2`.
