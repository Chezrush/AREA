# ValuePill (mobile)

A value taken from an earlier step, shown by its name.

## Usage

```tsx
<ValuePill label={t('value.subject')} />
```

## Props

- `label`, `mark`, `size` (`inline`, `pick`), `onPress`, `error`, `errorLabel`: as on the web.

## On mobile

A missing value is read with `errorLabel` and shows an icon. A small pill has a larger touch target than it looks. Web counterpart: [`ValuePill`](../components/ValuePill.md).
