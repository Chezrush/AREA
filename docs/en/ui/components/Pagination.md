# Pagination

The foot of a long list: where the reader is, and the pages around.

## Usage

```tsx
<DataTable {...table} footer={<Pagination summary={summary} previousLabel={t('previous')}
  nextLabel={t('next')} onNext={next} />} />
```

## Props

- `summary`, `hints?`.
- `previousLabel, nextLabel, onPrevious?, onNext?`: a side without a handler is disabled.

## Notes

The summary is announced when it changes.
