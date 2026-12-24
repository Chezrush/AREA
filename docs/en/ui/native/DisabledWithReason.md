# DisabledWithReason (mobile)

A disabled control with the reason written next to it.

## Usage

```tsx
<DisabledWithReason reason={t('twitch.reconnect')}>
  {(reason) => <Button label={t('enable')} isDisabled accessibilityHint={reason} />}
</DisabledWithReason>
```

## Props

- `reason`.
- `children(reason)`: renders the control; give it the reason as its hint.

## On mobile

React Native has no `aria-describedby`: the render function gets the reason itself, not an id. Web counterpart: [`DisabledWithReason`](../components/DisabledWithReason.md).
