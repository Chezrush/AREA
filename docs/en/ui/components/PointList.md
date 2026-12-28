# PointList

Short lines of facts, such as permissions.

## Usage

```tsx
<PointList title="What AREA can do" points={[{ id: 'a', text: 'Read issues', marker: 'check' }]} />
```

## Props

- `title`: Above the list, and its name.
- `points`: `{ id, text, marker?, icon?, markerLabel? }`; `icon` draws what the line is about, instead of a tick or a cross.
- `titleLevel`: Makes the title a heading, 3 or 4.

## Notes

A cross or a tick is not read: give `markerLabel` when a list mixes both.
