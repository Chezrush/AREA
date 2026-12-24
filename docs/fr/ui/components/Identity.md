# Identity

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Identity.md).

De qui ou de quoi parle une ligne, avec son image.

## Utilisation

```tsx
<Identity leading={<Avatar initials="LM" />} name="Léa Martin" detail="lea@example.fr" href="/users/1" />
```

## Props

- `name` : écrit en gras.
- `leading` : un `Avatar` ou un `ServiceDrop`.
- `detail` : une deuxième ligne, comme une adresse e-mail ou une clé.
- `href` : le nom devient un lien.

## Notes

Fait pour la première cellule d’une `DataTable`.
