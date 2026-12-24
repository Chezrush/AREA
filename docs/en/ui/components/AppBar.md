# AppBar

The floating bar at the top of a full screen task, such as the builder.

## Usage

```tsx
<AppBar back={{ href: '/areas', label: 'Back' }} overline="Name" title={title} onTitleChange={setTitle}>…</AppBar>
```

## Props

- `back`, `overline`, `title`.
- `onTitleChange`: Makes the title an input.
- `children`: State and actions.

## Notes

The main navigation and its phone dock are SideNav.
