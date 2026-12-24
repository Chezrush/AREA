# ServiceCard (mobile)

The block of one linked service that deserves attention: it needs a new sign-in, or it has just been connected.

## Usage

```tsx
<ServiceCard name="Twitch" account={account} mark="Tw" provider="twitch" state="attention"
  status={{ icon: Unplug, label: t('reconnect') }} message={t('waiting')} action={button} />
```

## Props

- `name`, `account`, `mark`, `provider` (draws the official logo).
- `state`: `attention` (grenadine) or `connected` (pistache).
- `status`: `{ icon, label }`, `message`, `action`.
- `error`: why the connection failed, under the card, without motion.
- `isFresh`: it has just been connected. The green pours, the drop falls back, sparks fly and the message is announced.

## On mobile

When motion is reduced the green fades in 150 ms, with no sparks and no fall. The web `ServiceCard` differs: see [its page](../components/ServiceCard.md).
