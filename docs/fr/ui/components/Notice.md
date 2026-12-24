# Notice

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Notice.md).

Un message sur l’état d’une page ou du produit.

## Utilisation

```tsx
<Notice kind="warning" title={t('gmail.expiring')} />
```

## Props

- `title, body` : Message.
- `kind` : `info` (défaut), `warning`, `danger` (`role="alert"`), `maintenance`.
- `action` : Un contrôle sous le texte.
- `onDismiss, dismissLabel` : Le rend fermable.

## Notes

Appelé Banner dans certains plans ; Notice est le nom de la Passation.
