# ListRow (mobile)

Lines grouped on one surface.

## Usage

```tsx
<List title={t('connected')}>
  <ListRow leading={drop} title="GitHub" subtitle={account} onPress={open} />
</List>
```

## Props

- `List`: `children`, `label`, `title` (section heading above the group), `isBare` (no surface, calm states written without a chip: the list of a `Sheet` or a `Card`).
- `ListRow`: `title`, `subtitle`, `leading`, `value`, `count` (a number to act on), `trailing`, `onPress`, `hasChevron` (`false` removes the iOS chevron when `trailing` already ends the row).

## On mobile

A chevron on iOS only. A control in `trailing` stays outside of the row's own target. Web counterpart: [`ListRow`](../components/ListRow.md).
