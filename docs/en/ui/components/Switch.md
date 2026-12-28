# Switch

An immediate on or off.

## Usage

```tsx
<Switch label={t('areas.enable', { name })} isSelected={enabled} onChange={toggle} />
```

## Props

- `label`: Says what is switched.
- `showLabel`: Writes the label next to the control.
- `isSelected, defaultSelected, onChange, isDisabled`: Value and state.
- `isLabelFirst`: Shows the label before the switch; on a line of its own the switch goes to the far end.
- `isReadOnly`: Keeps the state and the focus, such as while the server answers.

## Notes

On, the knob is pistachio with a tick, on a cassis track. It stretches like a drop: this is a transition of `left` and `right`, removed when motion is reduced. The loading and error states of the handover are not built.
