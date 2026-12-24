# Avatar

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Avatar.md).

Une personne ou une équipe, en image ou en initiales. `AvatarStack` en superpose plusieurs.

## Utilisation

```tsx
<Avatar initials="VA" color="curacao" />
```

## Props

- `initials, src` : Initiales, remplacées par l'image quand il y en a une.
- `color` : `mandarine` (défaut), `curacao`, `litchi`, `pistache`, `grenadine`.
- `size, shape` : `sm`, `md` (défaut), `lg` ; `person` (défaut) ou `team`.
- `label` : Nomme l'avatar quand le nom n'est pas écrit à côté.

## À faire

Ne pas mettre de label à côté d'un nom écrit.

## À éviter

Une couleur qui porte un sens.

## Écart avec la Passation

La prop `image` de la Passation s'appelle ici `src` ; `label` et `shape` sont ajoutées. `AvatarStack` reçoit les avatars en `children`.
