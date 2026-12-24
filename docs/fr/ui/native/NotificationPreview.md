# NotificationPreview (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/NotificationPreview.md).

Un exemple de notification, avant de demander l'autorisation.

## Utilisation

```tsx
<Sheet title={t('notify.title')} closeLabel={t('close')} preview={<NotificationPreview icon={logo} app="AREA" time={t('now')} title={title} body={body} />}>
```

## Props

- `icon`, `app`, `time`, `title`, `body`.

## Sur mobile

Lu comme un seul bloc. La boîte d'autorisation elle-même appartient au système.
