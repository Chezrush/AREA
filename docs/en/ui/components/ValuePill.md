# ValuePill

A value taken from an earlier step, shown by its name.

## Usage

```tsx
<ValuePill label={t('keys.subject')} mark={drop} onPress={change} />
```

## Props

- `label`: Name for a person.
- `mark`: Small ServiceDrop.
- `error, errorLabel`: The reference is broken.
- `onPress`: Makes it a button.

## Notes

It only displays: the substitution of `{{ … }}` is done by the server.
