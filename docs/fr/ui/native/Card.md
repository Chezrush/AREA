# Card (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Card.md).

Une surface qui regroupe un contenu lié.

## Utilisation

```tsx
<Card variant="curacao" onPress={open} accessibilityLabel={name}>
  <Heading level={3}>{name}</Heading>
</Card>
```

## Props

- `variant` : `surface` (défaut), `soft` ou un sirop.
- `isNested` : dans une autre carte, coins et marges plus petits.
- `onPress` avec `accessibilityLabel` : toute la carte est un bouton.

## Sur mobile

Les textes, titres et boutons au trait dans un sirop prennent son encre. Là où le web prend `href`, ici c'est `onPress`. Équivalent web : [`Card`](../components/Card.md).
