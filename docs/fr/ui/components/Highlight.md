# Highlight

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Highlight.md).

Un texte où ce que la recherche a trouvé est surligné.

## Utilisation

```tsx
<ListRow title={<Highlight text={name} query={search} />} />
```

## Props

- `text` : le texte entier.
- `query` : la recherche ; chaque occurrence est surlignée, quelle que soit la casse.

## Notes

Rend un élément `mark`. Une recherche vide ne surligne rien. Les accents comptent.
