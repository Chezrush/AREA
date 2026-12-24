# SyrupBanner

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SyrupBanner.md).

Un bloc de sirop qui attire l’attention : une mise en avant, une connexion cassée ou une promesse.

## Utilisation

```tsx
<SyrupBanner tone="grenadine" title="Twitch" text="…" actions={<Button variant="ink" … />} />
```

## Props

- `tone` : le sirop.
- `size` : `strip`, `row` (défaut) ou `hero`.
- `leading`, `overline`, `title`, `level`, `text`, `actions`, `aside` : son contenu.

## Notes

À l’intérieur, un Button `ink` est cassis, et les StatusBadge sont dessinés comme sur une AreaCard.
