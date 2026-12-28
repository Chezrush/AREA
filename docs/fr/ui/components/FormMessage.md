# FormMessage

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FormMessage.md).

Le résultat de l’envoi d’un formulaire entier.

## Utilisation

```tsx
<FormMessage kind="error">{t('signin.failed')}</FormMessage>
```

## Props

- `children` : Le message.
- `kind` : `error` (défaut, `role="alert"`) ou `success` (`role="status"`).
- `isAnnounced` : `false` dans une région qui annonce déjà ce qui y apparaît.

## Notes

L’erreur d’un seul champ va sous ce champ, avec sa prop `error`.
