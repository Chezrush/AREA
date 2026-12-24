# Avatar (mobile)

A person or a team, as a picture or initials.

## Usage

```tsx
<AvatarStack>{members.map((m) => <Avatar key={m.id} initials={m.initials} />)}</AvatarStack>
```

## Props

- `initials`, `src`, `label` (leave it out when the name is written).
- `color`, `size`: `sm`, `md`, `lg`, `xl`; `shape`: `person` or `team`.
- `AvatarStack`: overlaps its children.

## On mobile

Without `label` it is hidden from TalkBack and VoiceOver. Web counterpart: [`Avatar`](../components/Avatar.md).
