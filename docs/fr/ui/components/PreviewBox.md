# PreviewBox

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PreviewBox.md).

Ce que quelqu’un d’autre verra, montré avant de l’appliquer : `PreviewBox` et `SidebarItemPreview`.

## Utilisation

```tsx
<PreviewBox label={t('ownerSees')} icon={Hand}>{reason}</PreviewBox>
<SidebarItemPreview label={t('inSidebar')} icon={ChartLine} itemLabel={name} note={t('newTab')} />
```

## Props

- `PreviewBox` : `label`, `children` et une `icon` facultative avant le texte.
- `SidebarItemPreview` : `label`, `icon`, `itemLabel` et une `note` facultative.

## Notes

Ce sont deux figures nommées par leur libellé. L’aperçu du lien de la barre ne se suit pas.
