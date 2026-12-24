# Chip (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Chip.md).

Une courte étiquette : catégorie, valeur, adresse déjà saisie.

## Utilisation

```tsx
<Chip label={tag} variant="soft" onRemove={remove} removeLabel={t('common.remove', { tag })} />
```

## Props

- `label`, `icon`.
- `variant` : `solid` (défaut), `soft`, `bare`.
- `tone` : une étiquette en sirop.
- `onRemove`, `removeLabel`.

## Sur mobile

Le bouton de retrait fait 26 de large avec une zone d'appui de 48. Équivalent web : [`Chip`](../components/Chip.md).
