# AreaCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/AreaCard.md).

Un AREA dans une liste.

## Utilisation

```tsx
<AreaCard name={area.name} href={`/areas/${area.id}`} chain={<FlowChain … />} />
```

## Props

- `name, href` : Titre et son lien.
- `chain` : Un FlowChain.
- `status, meta` : StatusBadge et dernière exécution.
- `actions` : Switch ou Menu.
- `isPaused` : Grise le nom ; ajouter aussi un état en mots.

## Notes

Le titre est un `h3` : à placer sous un `h2`.
