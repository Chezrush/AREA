# Notice

A message about the state of a page or of the product.

## Usage

```tsx
<Notice kind="warning" title={t('gmail.expiring')} />
```

## Props

- `title, body`: Message. `body` may hold a `Code` or a `Link`.
- `kind`: `info` (default), `warning`, `danger` (`role="alert"`), `maintenance`.
- `action`: A control at the end of the line, under the text below 640 px.
- `icon`: Replaces the icon of the kind, such as `WifiOff` for a lost connection.
- `onDismiss, dismissLabel`: Makes it closable.
- `kind="plain"`: A notice without a glyph.

## Notes

Named Banner in some plans; Notice is the name of the handover.
