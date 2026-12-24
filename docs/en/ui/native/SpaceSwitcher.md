# SpaceSwitcher (mobile)

The space in use, and the way to another one.

## Usage

```tsx
<SpaceSwitcher title={t('space.switch')} closeLabel={t('close')} sections={sections}
  selected={spaceId} onChange={setSpaceId} note={t('space.web')} />
```

## Props

- `sections`: `{ title, spaces }`; a space is `{ id, name, detail, initials, color, kind }`.
- `selected`, `onChange(id)`, `title`, `closeLabel`, `note`, `defaultOpen` (starts with the sheet open).

## On mobile

A pill (less round on Android) that opens a `Sheet` of radio rows.

`style` places the button.
