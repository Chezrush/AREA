# Checkbox (mobile)

A box that is ticked or not, with its label.

## Usage

```tsx
<Checkbox label={t('signup.terms')} isSelected={accepted} onChange={setAccepted} />
```

## Props

- `label`, `error`.
- `isSelected`, `defaultSelected`, `isIndeterminate`, `onChange`, `isDisabled`.

## On mobile

No `name`, `value` nor `isRequired`: the screen validates. Web counterpart: [`Checkbox`](../components/Checkbox.md).
