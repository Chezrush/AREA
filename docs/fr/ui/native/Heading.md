# Heading (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Heading.md).

Un titre. Le niveau donne la structure, la taille seulement l'aspect.

## Utilisation

```tsx
<Heading level={1}>{t('history.title')}</Heading>
```

## Props

- `level` : de 1 à 6.
- `size` : `hero`, `page`, `banner`, `section`, `card`, `title`, `subtitle`.

## Sur mobile

Les titres affiches utilisent la police AREA Poster et suivent la largeur de la fenêtre sous 640. Équivalent web : [`Heading`](../components/Heading.md).
