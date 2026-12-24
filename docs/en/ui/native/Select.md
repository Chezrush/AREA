# Select (mobile)

A single choice in a list that opens.

## Usage

```tsx
<Select label={t('settings.theme')} placeholder={t('common.choose')} options={themes} value={theme} onChange={setTheme} />
```

## Props

- `label`, `hint`, `error`, `options`, `placeholder`, `icon`.
- `value`, `defaultValue`, `onChange`, `isDisabled`.
- `cancelLabel`: adds a button that closes the list.

## On mobile

The list is a bottom sheet on iOS and a dialog on Android; Back and the iOS escape gesture close it. No `name` nor `isRequired`. Web counterpart: [`Select`](../components/Select.md).
