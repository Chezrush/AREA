# LiveRun (mobile)

A run followed as it goes: a huge chain in the colour of the AREA that slides to the running step, its steps under it.

## Usage

```tsx
<LiveRun title={area.name} meta={meta} header={header} chain={{ steps, summary, activeIndex }}>
  <StepList label={t('run.steps')} steps={runSteps} />
</LiveRun>
```

## Props

- `title`, `meta`, `tone`.
- `header`: back button, StatusBadge, Switch.
- `chain`: the props of a FlowChain without `size` and `tone`.
- `children`: a StepList or a RunTimeline.
- `topInset`: room for the status bar.

## On mobile

Put it in a scroll view. The chain is centred in the width of the component, such as one pane of a tablet. With reduced motion the chain jumps to the running step.
