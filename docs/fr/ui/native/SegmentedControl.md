# SegmentedControl (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/SegmentedControl.md).

Une courte rangée de filtres ou de choix exclusifs.

## Utilisation

```tsx
<SegmentedControl label={t('history.filter')} options={filters} selected={selected} onChange={setSelected} />
```

## Props

- `label`, `isLabelVisible`, `options` (`id`, `label`, `icon`, `count`).
- `selected`, `onChange`, `isMultiple`.

## Sur mobile

Les segments exclusifs sont des boutons radio ; avec `isMultiple`, des boutons bascule. Équivalent web : [`SegmentedControl`](../components/SegmentedControl.md).
