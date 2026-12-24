# EmptyState (mobile)

What a list shows when it has nothing.

## Usage

```tsx
<EmptyState title={t('empty.title')} body={t('empty.body')} action={<Button label={t('open')} isFullWidth />} />
```

## Props

- `title`, `body`, `action`.
- `illustration`: three drops by default, `null` removes it.
- `level`: 2 by default.

## On mobile

Actions are stacked, full width. Web counterpart: [`EmptyState`](../components/EmptyState.md).
