# ThemePicker

The choice of the theme among System, Light and Dark, each with a preview.

## Usage

```tsx
const { theme, setTheme } = useTheme();
<ThemePicker label={t('theme')} labels={names} value={theme} onChange={setTheme} />
```

## Props

- `label`: Names the group.
- `labels`: `{ system, light, dark }`.
- `hint`: Help under the cards.
- `value, onChange`: A `ThemeChoice`.

## Notes

A radio group: the chosen card has a thicker border and a filled dot. The previews use the tokens of their own theme.
