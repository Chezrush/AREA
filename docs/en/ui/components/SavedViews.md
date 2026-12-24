# SavedViews

The ready made filters of a list, one link each.

## Usage

```tsx
<SavedViews label={t('views')} views={views} current="all" actions={copyLink} />
```

## Props

- `label`, `views`: `{ id, label, href, count?, isSaved? }`, `current`.
- `actions`: ToolButtons at the end of the row.

## Notes

Each view has its address, so it can be shared. Use `Tabs` for parts of one subject.

On a phone the views stay on one line that scrolls, and the actions take the next one.
