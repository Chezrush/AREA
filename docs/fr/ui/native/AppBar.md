# AppBar (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/AppBar.md).

Le haut d'un écran atteint depuis un autre.

## Utilisation

```tsx
<AppBar onBack={goBack} backLabel={t('back.areas')} center={badge} trailing={toggle} />
```

## Props

- `onBack`, `backLabel`, `backIcon` : `back` (défaut) ou `close`.
- `center`, `trailing` : un badge, un interrupteur.
- `color` : l'encre de la flèche nue (Android). Par défaut, celle de la couleur derrière la barre.

## Sur mobile

iOS dessine un chevron dans une goutte sombre, Android une flèche nue ; les deux cibles font 48.
