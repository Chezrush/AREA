# Meter (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Meter.md).

Une quantité dans un intervalle connu.

## Utilisation

```tsx
<Meter label={t('usage.runs')} value={62} />
```

## Props

- `label`, `value`, `max` (100), `valueLabel` : comme sur le web.
- `icon`, `tone` (`default`, `danger`), `isValueHidden` quand le libellé dit tout.

## Sur mobile

Annoncé comme une barre de progression avec sa valeur en mots. La barre grandit une fois, sauf si les animations sont réduites. Équivalent web : [`Meter`](../components/Meter.md).
