# Button

The main control for an action, or for a navigation that must stand out.

## Usage

```tsx
<Button label={t('areas.create')} icon={Plus} onPress={create} />
```

## Props

- `label`: Visible text.
- `variant`: `primary` (default), `ink`, `line`, `soft`, `danger`, `cassis`, `quiet` (words
  and an icon without a ground, beside another button).
- `size`: `md` (default, 60 px) or `sm` (46 px).
- `isFullWidth`: Takes the whole width, as the submit button of a form.
- `icon, iconPosition`: A Lucide icon, at the `start` (default) or the `end`.
- `href`: Renders a link that looks like a button.
- `onPress, type`: Action, and HTML type (`button` by default).
- `isDisabled, isPending, pendingLabel`: States; a disabled button keeps its colours, faded: say why beside it with `DisabledWithReason`; `pendingLabel`, required with `isPending`, is announced while pending. A form can still be submitted with Enter meanwhile: its `onSubmit` must guard itself.
- `variant="cassis"`: A dark pill for a button on a syrup, the same in both themes.
- `aria-label`: Read instead of the label, to tell alike buttons apart. It must contain the label.

## Do

One `primary` button per view; a label that starts with a verb.

## Avoid

Two `primary` buttons side by side; `danger` for anything that can be undone.

## Look

A pill that sinks under the finger and springs back, and rises a little under the pointer; neither moves when motion is reduced. `primary` is mandarine, `danger` grenadine, `line` takes the colour of the text around it so that it also reads on a syrup.
