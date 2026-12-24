# SegmentedControl

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SegmentedControl.md).

Une courte rangée de filtres ou de choix exclusifs.

## Utilisation

```tsx
<SegmentedControl label={t('filter')} options={options} selected={filter} onChange={setFilter} />
```

## Props

- `label` : Nomme le groupe.
- `isLabelVisible` : Écrit le libellé au-dessus des segments. Masqué par défaut.
- `options` : `{ id, label, icon?, count? }`.
- `selected, onChange` : Identifiants choisis.
- `isMultiple` : Plusieurs à la fois (`aria-pressed`) ; sinon des boutons radio, un toujours choisi.

## Notes

Cinq segments au plus.
