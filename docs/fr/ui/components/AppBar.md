# AppBar

> Traduction. La référence est la [page anglaise](../../../en/ui/components/AppBar.md).

La barre flottante en haut d’une tâche plein écran, comme le builder.

## Utilisation

```tsx
<AppBar back={{ href: '/areas', label: 'Back' }} overline="Name" title={title} onTitleChange={setTitle}>…</AppBar>
```

## Props

- `back`, `overline`, `title`.
- `onTitleChange` : fait du titre un champ.
- `children` : état et actions.

## Notes

La navigation principale et son dock sur téléphone sont SideNav.
