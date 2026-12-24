# DisabledWithReason (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/DisabledWithReason.md).

Un contrôle désactivé avec la raison écrite à côté.

## Utilisation

```tsx
<DisabledWithReason reason={t('twitch.reconnect')}>
  {(reason) => <Button label={t('enable')} isDisabled accessibilityHint={reason} />}
</DisabledWithReason>
```

## Props

- `reason`.
- `children(reason)` : rend le contrôle ; lui donner la raison en indication.

## Sur mobile

React Native n'a pas `aria-describedby` : la fonction reçoit la raison elle-même, pas un identifiant. Équivalent web : [`DisabledWithReason`](../components/DisabledWithReason.md).
