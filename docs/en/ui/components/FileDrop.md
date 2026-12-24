# FileDrop

A zone that takes one file, and `FileSummary` for the file chosen.

## Usage

```tsx
<FileDrop label="Drop a file" hint="or click" accept={['.json']} onSelect={read} />
```

## Props

- `label`, `hint`, `accept`, `onSelect`: The zone.
- `FileSummary`: `name`, `detail`, `isInvalid` with `invalidLabel`.
- `FileButton`: `label`, `accept`, `onSelect`, a button that opens the chooser.

## Notes

The file can be chosen with the keyboard. The server checks it again.

`accept` also applies to a dropped file; a refused one goes to `onReject` so that the screen can say why.
