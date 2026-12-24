# Avatar

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Avatar.md).

Une personne ou une équipe, en image ou en initiales. `AvatarStack` en superpose plusieurs.

## Utilisation

```tsx
<Avatar initials="VA" color="curacao" />
```

## Props

- `initials, src` : Initiales, remplacées par l'image quand il y en a une.
- `color` : `mandarine` (défaut), `curacao`, `litchi`, `pistache`, `grenadine`, `orgeat`, `cassis`.
- `size, shape` : `sm` (32 px), `md` (défaut, 36 px), `lg` (48 px), `xl` (80 px) ; `person` (défaut) ou `team`.
- `label` : Nomme l'avatar quand le nom n'est pas écrit à côté.
- `color="ink"` : La couleur du texte, pour le compte de la navigation.

## À faire

Ne pas mettre de label à côté d'un nom écrit.

## À éviter

Une couleur qui porte un sens.

## Écart avec la Passation

La prop `image` de la Passation s'appelle ici `src` ; `label` et `shape` sont ajoutées. `AvatarStack` reçoit les avatars en `children`.
