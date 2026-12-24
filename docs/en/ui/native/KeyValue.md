# KeyValue (mobile)

Facts about one thing, each with its name.

## Usage

```tsx
<KeyValue layout="stacked" rows={[{ label: t('mail.to'), value: address }]} />
```

## Props

- `rows`: `{ label, value }`.
- `layout`: `columns` (default) or `stacked`.

## On mobile

Each name and its value are read together. Web counterpart: [`KeyValue`](../components/KeyValue.md).
