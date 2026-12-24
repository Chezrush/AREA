# SyrupBanner

A block of syrup that calls for attention: a feature, a broken connection or a promise.

## Usage

```tsx
<SyrupBanner tone="grenadine" title="Twitch" text="…" actions={<Button variant="ink" … />} />
```

## Props

- `tone`: The syrup.
- `size`: `strip`, `row` (default) or `hero`.
- `leading`, `overline`, `title`, `level`, `text`, `actions`, `aside`: Its content.

## Notes

Inside it an `ink` Button is cassis, and StatusBadges are drawn as on an AreaCard.
