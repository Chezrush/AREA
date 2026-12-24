# StatusBadge

The state of an AREA, a run or a connection, as an icon and a word.

## Usage

```tsx
<StatusBadge {...runStatus[run.state]} label={t(`run.state.${run.state}`)} />
```

## Props

- `kind`: `ok`, `bad`, `warn`, `live`, `neutral`, `ink`.
- `icon, label`: Both required. The `LoaderCircle` icon spins.
- `runStatus`: Kind and icon of each of the eight run states of the API.

## Notes

In an `AreaCard`, `ok` and `neutral` are written without a background, and `live`, `warn` and `bad` turn cassis to stand out on the syrup. A badge that changes while the page is open needs a `role="status"` region around it.
