# Timeline

What happened, from the newest to the oldest.

## Usage

```tsx
<Timeline days={[{ id: 'today', label: t('today'), events }]} />
```

## Props

- `days`: `{ id, label?, events }`; an event is `{ id, time, title, text?, author?, icon?, tone? }`.
- `variant`: `thread` (default, dots) or `log` (time first).

## Notes

The steps of one run are a `RunTimeline`.
