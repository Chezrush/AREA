# RunList and RunRow (mobile)

The runs of one day, one line each, as the history screen.

## Usage

```tsx
<RunList title={t('history.today')}>
  <RunRow time="14:20" title={area.name} subtitle={summary} status={badge} mark={drop} onPress={open} />
</RunList>
```

## Props

- `RunList`: `title` (the day, a header) or `label`; the children are `RunRow` elements.
- `RunRow`: `title`, `subtitle`, `time`, `status` (StatusBadge), `detail`, `mark` (ServiceDrop), `onPress`. The `subtitle` is optional.

## On mobile

`onPress` replaces the `href` of the web, and `mark` replaces its `chain`, which the web hides on a narrow screen. A success is written bare. Web counterpart: `RunList` in `@area/ui`.
