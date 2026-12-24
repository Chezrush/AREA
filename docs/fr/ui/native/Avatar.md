# Avatar (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Avatar.md).

Une personne ou une équipe, en image ou en initiales.

## Utilisation

```tsx
<AvatarStack>{members.map((m) => <Avatar key={m.id} initials={m.initials} />)}</AvatarStack>
```

## Props

- `initials`, `src`, `label` (à omettre quand le nom est écrit).
- `color`, `size` : `sm`, `md`, `lg`, `xl` ; `shape` : `person` ou `team`.
- `AvatarStack` : superpose ses enfants.

## Sur mobile

Sans `label`, il est masqué à TalkBack et VoiceOver. Équivalent web : [`Avatar`](../components/Avatar.md).
