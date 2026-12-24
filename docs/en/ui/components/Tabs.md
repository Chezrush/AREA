# Tabs

Views of one subject, one at a time.

## Usage

```tsx
<Tabs label={t('runs')} items={items} selected={tab} onChange={setTab} />
```

## Props

- `label`: Names the row of tabs.
- `items`: `{ id, label, count?, content }` or `{ …, href }`.
- `selected, defaultSelected, onChange`: Current tab.
- `variant`: `line` (default) or `pills`.

## Notes

Pills, with the count written next to the label. The row scrolls under 640 px.
