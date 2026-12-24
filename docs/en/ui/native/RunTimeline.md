# RunTimeline (mobile)

What happened during one run, step by step.

## Usage

```tsx
<RunTimeline label={t('run.steps')} steps={steps} />
```

## Props

- `label`, `steps`: as on the web.
- `panelsLabel` (per step, mobile only): folds the panels under a button of this name. `isPanelsOpen` starts them open.
- `more` (per step, mobile only): a second folded group `{ label, panels }` after `detail`, such as the technical detail of an error.
- `isAhead` (per step, mobile only): a step that never ran is written fainter. Say it in words too, with `stateLabel`.
- `stateIcon` (per step, mobile only): replaces the icon of the state.

## On mobile

Values are written one under the other. The state is an icon and a word. Web counterpart: [`RunTimeline`](../components/RunTimeline.md).
