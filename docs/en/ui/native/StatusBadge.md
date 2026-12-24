# StatusBadge (mobile)

The state of an AREA, a run or a connection.

## Usage

```tsx
<StatusBadge {...runStatus.failed} label={t('run.failed')} />
```

## Props

- `kind`: `ok`, `neutral`, `live`, `warn`, `bad`, `ink`.
- `icon`, `label`: a state is never a colour alone. The loader spins.
- `runStatus`: the kind and icon of each state of a run.
- `isBare` writes it without its chip, such as at the end of a row.

## On mobile

Follows the chips of the boards: `ok` and `neutral` are soft, `live` pistache, `warn` outlined orgeat, `bad` grenadine. The web badge uses soft tints. Inside a block of an AREA (`AreaBlockContext`) a calm state is bare, `live` stays pistache and the others are cassis. A planned retry is soft, as on the boards. `LiveRun` and `RunTimeline` write `ok` and `neutral` bare, `RunList` writes `ok` bare. Web counterpart: [`StatusBadge`](../components/StatusBadge.md).
