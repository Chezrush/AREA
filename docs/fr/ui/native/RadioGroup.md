# RadioGroup (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/RadioGroup.md).

Un choix parmi quelques-uns, tous visibles.

## Utilisation

```tsx
<RadioGroup label={t('settings.theme')} options={themes} value={theme} onChange={setTheme} />
```

## Props

- `label`, `hint`, `error`, `options` (`id`, `label`, `isDisabled`).
- `value`, `defaultValue`, `onChange`, `isDisabled`.
- `isLabelVisible` : `false` quand un titre autour le dit déjà.

## Sur mobile

Le point est à l'encre sur Android, mandarine ailleurs. Pas de `name` ni de `isRequired`. Équivalent web : [`RadioGroup`](../components/RadioGroup.md).
