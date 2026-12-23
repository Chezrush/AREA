# RunTimeline

What happened during one run, step by step.

## Usage

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label`: Names the list.
- `steps`: `{ id, title, state, stateLabel, time?, detail? }`.

## Notes

Never put a token or a secret in `detail`.
