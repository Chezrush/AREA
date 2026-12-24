# NotificationPreview (mobile)

An example of a notification, before asking the permission.

## Usage

```tsx
<Sheet title={t('notify.title')} closeLabel={t('close')} preview={<NotificationPreview icon={logo} app="AREA" time={t('now')} title={title} body={body} />}>
```

## Props

- `icon`, `app`, `time`, `title`, `body`.

## On mobile

Read as one block. The permission dialog itself belongs to the system.
