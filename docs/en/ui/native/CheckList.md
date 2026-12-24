# CheckList (mobile)

What someone or something may do, line by line.

## Usage

```tsx
<CheckList allowedLabel={t('allowed')} deniedLabel={t('denied')}
  items={[{ label: t('role.run') }, { label: t('role.members'), isAllowed: false }]} />
```

## Props

- `items`: `{ label, isAllowed? }`, allowed by default.
- `allowedLabel`, `deniedLabel`: said before the line.

## On mobile

A tick or a cross, and the words for screen readers.
