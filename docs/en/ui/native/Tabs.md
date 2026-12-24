# Tabs (mobile)

Views of one subject, one at a time.

## Usage

```tsx
<Tabs label={t('filter')} items={[{ id: 'all', label: t('all') }]} selected={filter} onChange={setFilter} />
```

## Props

- `label`, `items`: `{ id, label, count?, content? }`.
- `selected`, `defaultSelected`, `onChange(id)`.
- `variant`: `ink` (default) for filters, `accent` for parts of a screen.

## On mobile

There is no `href`: a tab that is a page of its own navigates in `onChange`. Web counterpart: [`Tabs`](../components/Tabs.md).
