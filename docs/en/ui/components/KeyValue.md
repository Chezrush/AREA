# KeyValue

Facts about one thing, each with its name.

## Usage

```tsx
<KeyValue rows={[{ label: t('trigger'), value: trigger }]} />
```

## Props

- `rows`: `{ label, value }`; labels are unique.
- `layout`: `columns` (default) or `stacked`.

## Notes

Rendered as `dl`, `dt`, `dd`.
