# ScreenTitle (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ScreenTitle.md).

Le très grand titre d'un écran.

## Utilisation

```tsx
<ScreenTitle size="xl">{t('home.allGood')}</ScreenTitle>
```

## Props

- `children` : une chaîne.
- `size` : `xs` (titre d’un écran de détail), `sm`, `md` (défaut), `lg`, `xl`.
- `color`.

## Sur mobile

Un titre de niveau 1. Il rétrécit sur les petits téléphones et pour un mot long, jamais coupé en deux. Ses lettres montent l’une après l’autre, sauf mouvement réduit ; les lecteurs d’écran lisent le titre d’un bloc.
