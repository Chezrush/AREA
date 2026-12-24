# BuilderStep

A trigger, condition or reaction in the builder.

## Usage

```tsx
<BuilderStep mark={drop} title={step.title} isSelected={selected} onPress={select} />
```

## Props

- `mark, title, subtitle, status`: Content.
- `error`: What is wrong.
- `isTrigger`: The step that starts the AREA, in mandarine.
- `isNew`: The step was just added and pops in.
- `isSelected, isLive`: States.
- `onPress`: Selects the step.
- `tools`: ToolButtons under it; the last one goes to the end.
- `EmptyStep: label, description?, icon?, mark?, onPress?`: Place of a step not chosen yet. `mark` replaces the icon, such as by a pale drop. Without `onPress` it is only a note.

## Notes

Pass a ServiceDrop of size `lg`. Put a StepConnector between two steps, without any gap. A state badge is drawn without its pill background on a step.

Named StepCard in some plans. Moving between steps with the arrow keys belongs to the builder in `web/`, not to this card. The dragged state is not built.
