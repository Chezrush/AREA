# SelectionBar

The actions on the ticked rows of a list.

## Usage

```tsx
<SelectionBar countLabel={count} clearLabel={t('clear')} onClear={clear} actions={retry} />
```

## Props

- `countLabel, detail?`.
- `clearLabel, onClear`.
- `actions`: Buttons.

## Notes

Sticks to the bottom of the list. Render it only when something is ticked.
