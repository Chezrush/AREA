# Avatar

A person or a team, as a picture or initials. `AvatarStack` overlaps several.

## Usage

```tsx
<Avatar initials="VA" color="curacao" />
```

## Props

- `initials, src`: Initials, replaced by the picture when there is one.
- `color`: `mandarine` (default), `curacao`, `litchi`, `pistache`, `grenadine`, `orgeat`, `cassis`.
- `size, shape`: `sm` (32 px), `md` (default, 36 px), `lg` (48 px), `xl` (80 px); `person` (default) or `team`.
- `label`: Names the avatar when the name is not written next to it.
- `color="ink"`: The colour of the text, for the account of the navigation.

## Do

Leave the label out next to a written name.

## Avoid

A colour that carries a meaning.

## Difference from the handover

The handover prop `image` is `src` here; `label` and `shape` are added. `AvatarStack` takes the avatars as `children`.
