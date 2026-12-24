# KeyValue

Facts about one thing, each with its name.

## Usage

```tsx
<KeyValue rows={[{ label: t('trigger'), value: trigger }]} />
```

## Props

- `rows`: `{ label, value }`; labels are unique.
- `labelWidth`: `sm` (default), `md` or `lg`; everything stacks under 640 px.
- `layout`: `columns` (default) or `stacked`.

## Notes

Rendered as `dl`, `dt`, `dd`.
