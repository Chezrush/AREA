# RolloutSteps

Steps that happen one after the other, such as a progressive release or an incident.

## Usage

```tsx
<RolloutSteps label={t('release')} steps={steps} stateLabels={stateLabels} hasRails />
```

## Props

- `label`: name of the list.
- `steps`: `{ id, label, note, state, mark?, icon? }`, `state` is `done`, `current` or `todo`.
- `stateLabels`: name of each state.
- `hasRails`: lines between the steps.
- `title, children`: a heading above and a sentence under the steps, which then sit in a box.

## Notes

A done step shows a tick; the current one has `aria-current="step"`.
