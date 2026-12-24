# Heading

A title: the level gives the structure, the size only the look.

## Usage

```tsx
<Heading level={1}>{t('areas.title')}</Heading>
```

## Props

- `level`: 1 to 6, the place in the outline.
- `size`: `hero`, `page`, `banner`, `section`, `message` (a card that says one thing), `card` (poster), `title`, `subtitle`; by default follows the level.

## Do

One level 1 per page, no skipped level.

## Avoid

A level chosen for its size.

## Difference from the handover

Not in the handover inventory: added for the poster titles.
