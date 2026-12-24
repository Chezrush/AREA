# SpaceSwitcher (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/SpaceSwitcher.md).

L'espace utilisé, et l'accès à un autre.

## Utilisation

```tsx
<SpaceSwitcher title={t('space.switch')} closeLabel={t('close')} sections={sections}
  selected={spaceId} onChange={setSpaceId} note={t('space.web')} />
```

## Props

- `sections` : `{ title, spaces }` ; un espace est `{ id, name, detail, initials, color, kind }`.
- `selected`, `onChange(id)`, `title`, `closeLabel`, `note`, `defaultOpen` (démarre avec la feuille ouverte).

## Sur mobile

Une pastille (moins ronde sur Android) qui ouvre une `Sheet` de lignes radio.

`style` place le bouton.
