# TeamHeader (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/TeamHeader.md).

Le visage d'une équipe au-dessus de son nom.

## Utilisation

```tsx
<TeamHeader initials="SL" color="curacao" members={members} countLabel={t('members', { count: 8 })} />
```

## Props

- `initials`, `color`.
- `members` : `{ initials, color }`.
- `countLabel`.

## Sur mobile

Construit avec `Avatar` et `AvatarStack`, pour l'écran d'équipe et l'invitation.
