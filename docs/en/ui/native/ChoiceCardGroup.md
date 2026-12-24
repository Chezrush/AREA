# ChoiceCardGroup (mobile)

One choice among a few that each need an explanation.

## Usage

```tsx
<ChoiceCardGroup label={t('areas.audience')} choices={choices} onChange={setAudience} />
```

## Props

- `label`, `hint`, `error`, `choices` (`id`, `title`, `description`, `icon`, `disabledReason`).
- `columns`: 2 or 3, from a width of 640.
- `value`, `defaultValue`, `onChange`, `isDisabled`.

## On mobile

The description, or the reason, is the accessibility hint of its card. Web counterpart: [`ChoiceCardGroup`](../components/ChoiceCardGroup.md).
