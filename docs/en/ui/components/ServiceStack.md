# ServiceStack

The services of one record, overlapping, in a table cell or a row.

## Usage

```tsx
<ServiceStack label={t('services', { names })} services={[{ id: 'gm', mark: 'Gm', color: 'grenadine' }]} />
```

## Props

- `label`: the names of the services, read in place of the drops.
- `services`: `id`, `mark` and `color?` of each.

## Notes

For the chain of an AREA, where the order matters, use `FlowChain`.

Each service also takes `provider`, which draws its official logo instead of the letters.
