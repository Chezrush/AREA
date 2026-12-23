# Button

The main control for an action, or for a navigation that must stand out.

## Usage

```tsx
<Button label={t('areas.create')} icon={Plus} onPress={create} />
```

## Props

- `label`: Visible text.
- `variant`: `primary` (default), `ink`, `line`, `soft`, `danger`.
- `size`: `md` (default, 60 px) or `sm` (44 px).
- `icon, iconPosition`: A Lucide icon, at the `start` (default) or the `end`.
- `href`: Renders a link that looks like a button.
- `onPress, type`: Action, and HTML type (`button` by default).
- `isDisabled, isPending, pendingLabel`: States; `pendingLabel`, required with `isPending`, is announced while pending. A form can still be submitted with Enter meanwhile: its `onSubmit` must guard itself.

## Do

One `primary` button per view; a label that starts with a verb.

## Avoid

Two `primary` buttons side by side; `danger` for anything that can be undone.

## Difference from the handover

Sizes follow the Sirop boards (60 and 46 px), with 44 px for `sm`: the token of the smallest target.
