# StepConnector

The liquid neck between two steps: they read as one material.

## Usage

```tsx
<StepConnector onInsert={insert} insertLabel={t('builder.insert')} />
```

## Props

- `branch`: Word of the branch it starts.
- `onInsert, insertLabel`: Insert button.
- `isLive`: The run is passing here.
- `isDone`: The run went through.
- `isFromTrigger`: It hangs under the trigger and takes its colour.
- `isShort`: A shorter neck, such as above the button that adds a step.
- `endLabel`: End of the chain, a drip and this word.

## Notes

Put it right between two steps, without any gap. The elbow between the two branches of a condition is drawn by BuilderCanvas.
