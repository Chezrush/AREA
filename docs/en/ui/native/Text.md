# Text (mobile)

Running text in one of the styles of the design.

## Usage

```tsx
<Text variant="caption" tone="muted">{t('signup.hint')}</Text>
```

## Props

- `variant`: `body` (default), `strong`, `label`, `caption`.
- `tone`: `default`, `muted`, `danger`, `success`, `warning`.
- `isCentered`.

## On mobile

No `as`. The text follows the size set in the system and takes the ink of a coloured surface (`InkContext`). Web counterpart: [`Text`](../components/Text.md).
