# RadioGroup (mobile)

One choice among a few that are all visible.

## Usage

```tsx
<RadioGroup label={t('settings.theme')} options={themes} value={theme} onChange={setTheme} />
```

## Props

- `label`, `hint`, `error`, `options` (`id`, `label`, `isDisabled`).
- `value`, `defaultValue`, `onChange`, `isDisabled`.
- `isLabelVisible`: `false` when a title around already says it.

## On mobile

The dot is written in the ink on Android, in mandarine elsewhere. No `name` nor `isRequired`. Web counterpart: [`RadioGroup`](../components/RadioGroup.md).
