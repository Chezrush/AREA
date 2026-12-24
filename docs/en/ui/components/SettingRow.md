# SettingRow

One setting: what it does on the left, its control on the right. `SettingList` holds the rows.

## Usage

```tsx
<SettingList label={t('settings')}>
  <SettingRow title={t('attempts')} description={text} note={range}>
    {({ labelledBy, describedBy }) => <NumberStepper aria-labelledby={labelledBy} ... />}
  </SettingRow>
</SettingList>
```

## Props

- `title, badge?, description?, note?`.
- `children`: renders the control with the ids of the title and of the description.

## Notes

Stacks under 768 px.
