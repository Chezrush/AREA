# TabBar (mobile)

The destinations of the application.

## Usage

```tsx
<TabBar label={t('nav.main')} items={items} selected={route} onChange={navigate} />
```

## Props

- `label`, `items`: `{ id, label, icon, count? }`.
- `selected`, `onChange(id)`.
- `bottomInset`: room of the gesture area, 24 by default.

## On mobile

A floating dock with a sliding accent on iOS, a Material navigation bar on Android. The counterpart of the web `SideNav`.
