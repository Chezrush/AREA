# Identity

Who or what a row is about, with its picture.

## Usage

```tsx
<Identity leading={<Avatar initials="LM" />} name="Léa Martin" detail="lea@example.fr" href="/users/1" />
```

## Props

- `name`: written in bold.
- `leading`: an `Avatar` or a `ServiceDrop`.
- `detail`: a second line, such as an e-mail address or a key.
- `href`: the name is then a link.

## Notes

Made for the first cell of a `DataTable`.
