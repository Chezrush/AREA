# EmptyState

What a list shows when it has nothing.

## Usage

```tsx
<EmptyState title={t('areas.empty')} body={t('areas.emptyBody')} action={<Button label={t('areas.create')} />} />
```

## Props

- `title, body`: What is missing, and what to do.
- `action`: Usually a Button.
- `illustration`: Decorative.
- `level`: Heading level, 2 by default.

## Notes

The drop illustration of the handover is passed by the caller.
