# ServiceCard

One service: the linked account, what it allows and its actions.

## Usage

```tsx
<ServiceCard name="GitHub" mark={<ServiceDrop … />} account="lea">…</ServiceCard>
```

## Props

- `name`, `mark`, `account`, `detail`, `status`: The header.
- `children`: PointLists, chips of the AREAs that depend on it.
- `actions`: Buttons, kept at the bottom.
- `level`: Level of the title, 3 by default.

## Notes

It is an article named by the service. Lay several out with CardGrid.

`separator` ("·" by default) is the punctuation between the account and the detail; set it from the translations.
