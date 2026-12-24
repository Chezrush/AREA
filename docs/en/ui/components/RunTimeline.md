# RunTimeline

What happened during one run, step by step.

## Usage

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label`: Names the list.
- `steps`: `{ id, title, state, stateLabel, mark?, subtitle?, time?, attempts?, panels?, detail?, note? }`.
  - `mark`: ServiceDrop of size `md`.
  - `panels`: `{ title, rows }`, such as what the step received and produced.
  - `note`: A line under the card, such as the branch not taken.
- The run state `skipped` has its own dashed icon.

## Notes

Each step is a card. The neck under it turns pistache when the step succeeded. Never put a token or a secret in `detail` or `panels`.
