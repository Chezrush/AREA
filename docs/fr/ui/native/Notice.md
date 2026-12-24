# Notice (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Notice.md).

Un message sur l'état d'un écran ou du produit.

## Utilisation

```tsx
<Notice kind="warning" icon={WifiOff} title={t('offline.title')} body={t('offline.body')} action={retry} />
```

## Props

- `title`, `body`, `action` (sous le texte).
- `kind` : `info` (défaut), `warning`, `danger` (une alerte), `maintenance`.
- `icon` : remplace celle du type.
- `onDismiss` avec `dismissLabel`.

## Sur mobile

La bannière hors connexion de l'accueil est un Notice `warning`. Équivalent web : [`Notice`](../components/Notice.md).
