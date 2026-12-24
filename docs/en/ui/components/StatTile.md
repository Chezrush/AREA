# StatTile

One big number that leads to what it counts.

## Usage

```tsx
<StatTile badge={badge} value="18 204" linkLabel={t('seeRuns')} href="/runs" />
```

## Props

- `badge`: names what is counted.
- `value`: already formatted.
- `linkLabel, href`: together, or neither for a number that leads nowhere.

## Notes

With an address, the whole tile is one link.
