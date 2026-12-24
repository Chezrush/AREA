# Notice

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Notice.md).

Un message sur l’état d’une page ou du produit.

## Utilisation

```tsx
<Notice kind="warning" title={t('gmail.expiring')} />
```

## Props

- `title, body` : Message. `body` peut contenir un `Code` ou un `Link`.
- `kind` : `info` (défaut), `warning`, `danger` (`role="alert"`), `maintenance`.
- `action` : Un contrôle en fin de ligne, sous le texte en dessous de 640 px.
- `icon` : Remplace l’icône du type, comme `WifiOff` pour une connexion perdue.
- `onDismiss, dismissLabel` : Le rend fermable.
- `kind="plain"` : Un message sans pictogramme.

## Notes

Appelé Banner dans certains plans ; Notice est le nom de la Passation.
