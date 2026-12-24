# RunList

Runs or AREAs as lines of one surface, with `RunRow`.

## Usage

```tsx
<RunList title="Today"><RunRow time="14:32" title="…" subtitle="…" href="/runs/1" /></RunList>
```

## Props

- `title` or `label`, `children`.
- `RunRow`: `title`, `subtitle`, `time`, `chain`, `status`, `detail`, `href`.
- `isDivided`: A line between the rows. Without a chain, the status of a row is at its end.

## Notes

The chain is hidden in a narrow list, so the subtitle or the title must not depend on it. A linked row holds no other control.
