# ChoiceCardGroup (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ChoiceCardGroup.md).

Un choix parmi quelques-uns qui demandent chacun une explication.

## Utilisation

```tsx
<ChoiceCardGroup label={t('areas.audience')} choices={choices} onChange={setAudience} />
```

## Props

- `label`, `hint`, `error`, `choices` (`id`, `title`, `description`, `icon`, `disabledReason`).
- `columns` : 2 ou 3, à partir d'une largeur de 640.
- `value`, `defaultValue`, `onChange`, `isDisabled`.

## Sur mobile

La description, ou la raison, est l'indice d'accessibilité de la carte. Équivalent web : [`ChoiceCardGroup`](../components/ChoiceCardGroup.md).
