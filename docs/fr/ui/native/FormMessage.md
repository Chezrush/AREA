# FormMessage (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/FormMessage.md).

Le résultat de l'envoi d'un formulaire entier.

## Utilisation

```tsx
<FormMessage>{t('login.wrong')}</FormMessage>
```

## Props

- `children` : le message.
- `kind` : `error` (défaut) ou `success`.

## Sur mobile

Annoncé à l'apparition : zone dynamique sur Android, annonce sur iOS. Équivalent web : [`FormMessage`](../components/FormMessage.md).
