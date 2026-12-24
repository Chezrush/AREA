# Highlight

A text with what the search found in it marked.

## Usage

```tsx
<ListRow title={<Highlight text={name} query={search} />} />
```

## Props

- `text`: The whole text.
- `query`: What was searched; every occurrence is marked, whatever its case.

## Notes

Renders a `mark` element. An empty query marks nothing. Accents are not ignored.
