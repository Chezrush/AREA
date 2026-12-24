# SettingRow

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SettingRow.md).

Un réglage : ce qu’il fait à gauche, son contrôle à droite. `SettingList` contient les lignes.

## Utilisation

```tsx
<SettingList label={t('settings')}>
  <SettingRow title={t('attempts')} description={text} note={range}>
    {({ labelledBy, describedBy }) => <NumberStepper aria-labelledby={labelledBy} ... />}
  </SettingRow>
</SettingList>
```

## Props

- `title, badge?, description?, note?`.
- `children` : rend le contrôle avec les identifiants du titre et de la description.

## Notes

S’empile sous 768 px.
