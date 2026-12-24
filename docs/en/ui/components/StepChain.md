# StepChain

The steps of an AREA, read only, one card after the other.

## Usage

```tsx
<StepChain label={t('chain')} steps={steps} />
```

## Props

- `label`: name of the list.
- `steps`: `{ id, mark, title, subtitle, position?, status?, isTrigger?, note? }`; `mark` is a `ServiceDrop`, `note` is written under the card. `status` is a `StatusBadge` at the end of the card, such as whether the step is ready. `isTrigger` gives the card, and the link under it, the colour of the product.

## Notes

To edit a chain, use `BuilderStep`; to show what a run did, `RunTimeline`.
