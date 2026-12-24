# EmptyState

What a list shows when it has nothing.

## Usage

```tsx
<EmptyState title={t('areas.empty')} body={t('areas.emptyBody')} action={<Button label={t('areas.create')} />} />
```

## Props

- `title, body`: What is missing, and what to do.
- `action`: Usually a Button.
- `illustration`: Decorative, three drops by default; `null` removes it.
- `level`: Heading level, 2 by default.
- `size`: `full` (default), or `compact` for the card of a list or a panel.
- `icon`: The icon of the single drop of a compact card.
- `lead`: A strong sentence above the body of a compact card, such as why a role may not open a section.

## Notes

A card on the page, with a poster title. A compact card with a `lead` is narrower than the page.
