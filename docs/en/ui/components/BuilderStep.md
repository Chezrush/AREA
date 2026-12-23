# BuilderStep

A trigger, condition or reaction in the builder.

## Usage

```tsx
<BuilderStep mark={drop} title={step.title} isSelected={selected} onPress={select} />
```

## Props

- `mark, title, subtitle, status`: Content.
- `error`: What is wrong.
- `isSelected, isLive`: States.
- `onPress`: Selects the step.
- `tools`: ToolButtons under it.
- `EmptyStep: label, onPress`: Place of a step not chosen yet.

## Notes

Named StepCard in some plans. Moving between steps with the arrow keys belongs to the builder in `web/`, not to this card. The dragged state is not built.
