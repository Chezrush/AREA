# Disclosure

A part the reader opens when they need it, such as the raw error of a failed step.

## Usage

```tsx
<Disclosure title={t('technicalDetails')}>
  <pre>{error}</pre>
</Disclosure>
```

## Props

- `title`: What is hidden.
- `defaultExpanded`: Open at first. Closed by default.
- `level`: Level of the title in the page, 3 by default.
- `onExpandedChange`: Told when it opens or closes, such as to load the content only then.

## Notes

The title is a button that states whether the part is open. Do not hide what the reader needs to act.
