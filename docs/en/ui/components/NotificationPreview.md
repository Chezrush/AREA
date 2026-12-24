# NotificationPreview

A push notification as the phone will show it, before it is sent.

## Usage

```tsx
<NotificationPreview platform="ios" caption={t('preview.ios')} appName="AREA" time={t('now')} title={title} body={body} />
```

## Props

- `platform`: `ios` or `android`, the system whose look is imitated.
- `caption`: Says what is shown; it names the figure.
- `appName, time, title, body`: The content of the notification.

## Notes

The colours and fonts are those of the phones: they do not follow the theme of the page. The app icon
is decorative. Text wraps instead of being cut, so the preview does not show where a phone truncates.
