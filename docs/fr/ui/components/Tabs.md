# Tabs

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Tabs.md).

Des vues d’un même sujet, une à la fois.

## Utilisation

```tsx
<Tabs label={t('runs')} items={items} selected={tab} onChange={setTab} />
```

## Props

- `label` : Nomme la rangée d’onglets.
- `items` : `{ id, label, count?, content }` ou `{ …, href }`.
- `selected, defaultSelected, onChange` : Onglet courant.

## Notes

La rangée défile sur petit écran.
