# Stale

What was on screen when the connection was lost: dimmed, its controls disabled.

## Usage

```tsx
<Notice kind="warning" title={t('offline.title')} body={t('offline.body')} action={retry} />
<Stale isStale={!isOnline}>{content}</Stale>
```

## Props

- `isStale`: Dims the content and disables its native form controls.
- `children`: The content, in a column with the gap of the sections of a page.

## Notes

The content stays readable, links included. Controls that are not native form elements are not disabled. Write the reason outside of it, with a `Notice`.
