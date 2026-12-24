# ValuePill

A value taken from an earlier step, shown by its name.

## Usage

```tsx
<ValuePill label={t('keys.subject')} mark={drop} onPress={change} />
```

## Props

- `label`: Name for a person.
- `mark`: Small ServiceDrop, drawn as a plain tile in the pill.
- `size`: `inline` (default) in a text, `pick` in a list of values to choose.
- `error, errorLabel`: The reference is broken.
- `onPress`: Makes it a button.
- `href`: The pill is a link, such as an AREA that depends on a service.

## Notes

It only displays: the substitution of `{{ … }}` is done by the server.
