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

## Notes

The row scrolls on small screens.
