# HeroPanel (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/HeroPanel.md).

Un écran sur une chose : sa couleur en haut, ce qu'on peut faire en bas.

## Utilisation

```tsx
<HeroPanel color="mandarine" header={header}>
  <Button label={t('live.follow')} isFullWidth />
</HeroPanel>
```

## Props

- `color` : un sirop.
- `header` : sur la couleur ; son texte prend l'encre du sirop. Au-delà de 55 % de l'écran, il défile de son côté.
- `children` : dans le panneau arrondi, qui défile.
- `topInset`, `bottomInset` : place des barres système.
- `sideInset` : la place d'une encoche sur le côté, téléphone couché.
- `refreshControl` : un `RefreshControl`, pour tirer le panneau.

## Sur mobile

Sert à la vérification du serveur, au détail d'un AREA, au suivi en direct et à la fiche d'un modèle.
