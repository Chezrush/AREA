# EmptyState (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/EmptyState.md).

Ce qu'une liste affiche quand elle n'a rien.

## Utilisation

```tsx
<EmptyState title={t('empty.title')} body={t('empty.body')} action={<Button label={t('open')} isFullWidth />} />
```

## Props

- `title`, `body`, `action`.
- `illustration` : trois gouttes par défaut, `null` l'enlève.
- `level` : 2 par défaut.

## Sur mobile

Les actions sont empilées, sur toute la largeur. Équivalent web : [`EmptyState`](../components/EmptyState.md).
