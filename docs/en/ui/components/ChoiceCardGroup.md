# ChoiceCardGroup

One choice among a few that each need an explanation.

## Usage

```tsx
<ChoiceCardGroup label={t('role')} choices={roles} columns={3} onChange={setRole} />
```

## Props

- `label, hint, error`: Visible label, help under the control, and error message. The field is invalid while `error` is set.
- `choices`: `{ id, title, description?, icon?, mark?, disabledReason? }`; `mark` replaces the icon, such as an Avatar.
- `columns`: 1, 2 (default) or 3, stacked on small screens.
- `value, defaultValue, onChange`: Controlled or uncontrolled value.
- `isDisabled`: State.
- `isMarkBeside`: The `mark` of each card stands beside its title and description.

## Notes

Named ChoiceCard in the handover. `disabledReason` replaces the description, with a lock. The chosen card is inverted.
