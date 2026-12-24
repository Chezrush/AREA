# ServiceCard (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ServiceCard.md).

Le bloc d’un service relié qui mérite l’attention : il demande une nouvelle connexion, ou vient d’être connecté.

## Utilisation

```tsx
<ServiceCard name="Twitch" account={account} mark="Tw" provider="twitch" state="attention"
  status={{ icon: Unplug, label: t('reconnect') }} message={t('waiting')} action={button} />
```

## Props

- `name`, `account`, `mark`, `provider` (dessine le logo officiel).
- `state` : `attention` (grenadine) ou `connected` (pistache).
- `status` : `{ icon, label }`, `message`, `action`.
- `error` : pourquoi la connexion a échoué, sous la carte, sans animation.
- `isFresh` : il vient d’être connecté. Le vert se verse, la goutte retombe, des éclats partent et le message est annoncé.

## Sur mobile

Avec le mouvement réduit, le vert arrive en fondu de 150 ms, sans éclats ni chute. La `ServiceCard` web est différente : voir [sa page](../components/ServiceCard.md).
