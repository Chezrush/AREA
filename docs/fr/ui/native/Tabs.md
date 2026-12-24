# Tabs (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Tabs.md).

Les vues d'un sujet, une à la fois.

## Utilisation

```tsx
<Tabs label={t('filter')} items={[{ id: 'all', label: t('all') }]} selected={filter} onChange={setFilter} />
```

## Props

- `label`, `items` : `{ id, label, count?, content? }`.
- `selected`, `defaultSelected`, `onChange(id)`.
- `variant` : `ink` (défaut) pour des filtres, `accent` pour les parties d'un écran.

## Sur mobile

Pas de `href` : un onglet qui est une page navigue dans `onChange`. Équivalent web : [`Tabs`](../components/Tabs.md).
