# Banner

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Banner.md).

Une phrase qui vaut pour toute la page.

## Utilisation

```tsx
<Banner icon={Eye}>{t('readOnly')}</Banner>
```

## Props

- `icon`, `title?`, `children`, `actions?`.
- `tone` : `surface` (défaut), `outline`, `mandarine`, `curacao`, `grenadine`.
- `isLive` : la bannière est apparue sur une page ouverte et est annoncée.

## Notes

Utiliser `Notice` pour un message avec titre et corps sur fond doux.
