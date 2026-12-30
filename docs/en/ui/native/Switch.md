# Switch (mobile)

An immediate on or off.

## Usage

```tsx
<Switch label={t('areas.enable', { name })} isSelected={isActive} onChange={setActive} />
```

## Props

- `label`: says what is switched.
- `showLabel`: writes it next to the control.
- `isSelected`, `defaultSelected`, `onChange`, `isDisabled`.

## On mobile

68 by 44 in a target of 48 dp on Android, drawn here and not the system switch: the knob stretches like a drop, and jumps when motion is reduced. Web counterpart: [`Switch`](../components/Switch.md).
