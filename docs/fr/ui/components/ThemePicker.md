# ThemePicker

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ThemePicker.md).

Le choix du thème entre Système, Clair et Sombre, chacun avec un aperçu.

## Utilisation

```tsx
const { theme, setTheme } = useTheme();
<ThemePicker label={t('theme')} labels={names} value={theme} onChange={setTheme} />
```

## Props

- `label` : nomme le groupe.
- `labels` : `{ system, light, dark }`.
- `hint` : aide sous les cartes.
- `value, onChange` : un `ThemeChoice`.

## Notes

Un groupe de boutons radio : la carte choisie a une bordure plus épaisse et un point plein. Les aperçus utilisent les jetons de leur propre thème.
