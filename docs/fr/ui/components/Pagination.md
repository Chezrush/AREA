# Pagination

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Pagination.md).

Le pied d’une longue liste : où l’on est, et les pages voisines.

## Utilisation

```tsx
<DataTable {...table} footer={<Pagination summary={summary} previousLabel={t('previous')}
  nextLabel={t('next')} onNext={next} />} />
```

## Props

- `summary`, `hints?`.
- `previousLabel, nextLabel, onPrevious?, onNext?` : un côté sans fonction est désactivé.

## Notes

Le résumé est annoncé quand il change.
