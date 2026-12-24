# StepChain

The steps of an AREA, read only, one card after the other.

## Usage

```tsx
<StepChain label={t('chain')} steps={steps} />
```

## Props

- `label`: name of the list.
- `steps`: `{ id, mark, title, subtitle, position, note? }`; `mark` is a `ServiceDrop`, `note` is written under the card.

## Notes

To edit a chain, use `BuilderStep`; to show what a run did, `RunTimeline`.
