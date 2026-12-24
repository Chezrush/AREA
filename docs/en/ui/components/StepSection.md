# StepSection

A numbered part of a task done in order.

## Usage

```tsx
<StepSection number={1} title="Your accounts" state="done" stateLabel="done">…</StepSection>
```

## Props

- `number`, `title`, `children`: The part.
- `state`: `done`, `current`, `error` or `upcoming`.
- `stateLabel`: The state in words.

## Notes

The current part has `aria-current="step"`; the state is never a colour alone.

`separator` ("," by default) is the punctuation between the title and the state, as read aloud; set it from the translations.
