# CheckList (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/CheckList.md).

Ce que quelqu'un ou quelque chose peut faire, ligne par ligne.

## Utilisation

```tsx
<CheckList allowedLabel={t('allowed')} deniedLabel={t('denied')}
  items={[{ label: t('role.run') }, { label: t('role.members'), isAllowed: false }]} />
```

## Props

- `items` : `{ label, isAllowed? }`, permis par défaut.
- `allowedLabel`, `deniedLabel` : dits avant la ligne.

## Sur mobile

Une coche ou une croix, et les mots pour les lecteurs d'écran.
