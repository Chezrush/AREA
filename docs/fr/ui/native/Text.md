# Text (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Text.md).

Le texte courant dans l'un des styles du design.

## Utilisation

```tsx
<Text variant="caption" tone="muted">{t('signup.hint')}</Text>
```

## Props

- `variant` : `body` (défaut), `strong`, `label`, `caption`.
- `tone` : `default`, `muted`, `danger`, `success`, `warning`.
- `isCentered`.

## Sur mobile

Pas de `as`. Le texte suit la taille réglée dans le système et prend l'encre d'une surface colorée (`InkContext`). Équivalent web : [`Text`](../components/Text.md).
