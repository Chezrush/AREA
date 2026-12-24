# RunTimeline (mobile)

What happened during one run, step by step.

## Usage

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label`, `steps`: as on the web.
- `panelsLabel` (per step, mobile only): folds the panels under a button of this name.

## On mobile

Values are written one under the other. The state is an icon and a word. Web counterpart: [`RunTimeline`](../components/RunTimeline.md).
