# TabBar (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/TabBar.md).

Les destinations de l'application.

## Utilisation

```tsx
<TabBar label={t('nav.main')} items={items} selected={route} onChange={navigate} />
```

## Props

- `label`, `items` : `{ id, label, icon, count? }`.
- `selected`, `onChange(id)`.
- `bottomInset` : place de la zone de gestes, 24 par défaut.

## Sur mobile

Un dock flottant à l'accent glissant sur iOS, une barre de navigation Material sur Android. L'équivalent du `SideNav` web.
