# PreviewBox

What someone else will see, shown before it is applied: `PreviewBox` and `SidebarItemPreview`.

## Usage

```tsx
<PreviewBox label={t('ownerSees')} icon={Hand}>{reason}</PreviewBox>
<SidebarItemPreview label={t('inSidebar')} icon={ChartLine} itemLabel={name} note={t('newTab')} />
```

## Props

- `PreviewBox`: `label`, `children`, and an optional `icon` before the text.
- `SidebarItemPreview`: `label`, `icon`, `itemLabel`, and an optional `note`.

## Notes

Both are figures named by their label. The preview of the sidebar item cannot be followed.
