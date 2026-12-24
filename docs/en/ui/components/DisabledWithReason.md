# DisabledWithReason

A disabled control with the reason written next to it.

## Usage

```tsx
<DisabledWithReason reason={t('areas.connectFirst')}>
  {(id) => <Button label={t('enable')} isDisabled aria-describedby={id} />}
</DisabledWithReason>
```

## Props

- `reason`: Why, and what would make it usable.
- `children`: Function that renders the control with the id of the reason.
- `isFullWidth`: the control takes the whole width.

## Notes

A disabled button is not reached by Tab: keep the reason visible, never in a tooltip.
