# PageHeader

The top of a page: poster title, intro and actions.

## Usage

```tsx
<PageHeader title="My services" intro="…" actions={<Button … />} />
```

## Props

- `title`, `size`: See PosterTitle.
- `back`: `{ href, label }` of the parent page.
- `leading`, `overline`, `intro`, `meta`, `actions`: What surrounds the title.
- With `size="giant"`, the `intro` sits beside the title when there is room.

## Notes

Use one per page: the title is its level 1 heading.
