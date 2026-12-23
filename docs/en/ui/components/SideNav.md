# SideNav

The main navigation of the web application.

## Usage

```tsx
<SideNav label={t('nav')} header={<Logo />} items={items} current="areas" />
```

## Props

- `label`: Names the landmark.
- `items`: `{ id, label, icon, href, count? }`.
- `current`: Id of the page shown (`aria-current`).
- `header`: Above the links.

## Notes

Full from 1100 px, rail of icons from 768 px, a row under 768 px; the caller places that row at the bottom. The groups of the back-office are not built.
