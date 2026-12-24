# TeamHeader (mobile)

The face of a team above its name.

## Usage

```tsx
<TeamHeader initials="SL" color="curacao" members={members} countLabel={t('members', { count: 8 })} />
```

## Props

- `initials`, `color`.
- `members`: `{ initials, color }`.
- `countLabel`.

## On mobile

Built on `Avatar` and `AvatarStack`, for the team screen and the invitation.
