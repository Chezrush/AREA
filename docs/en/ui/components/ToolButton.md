# ToolButton

A quiet control for toolbars and rows, often an icon alone. It covers the "IconButton" need.

## Usage

```tsx
<ToolButton icon={Trash2} aria-label={t('areas.delete')} onPress={remove} />
```

## Props

- `icon`: A Lucide icon.
- `label or aria-label`: Exactly one: visible text, or the name of the icon.
- `context`: Read after the label and not shown, to tell alike rows apart.
- `onPress, isDisabled`: Action and state.
- `href, isNewTab`: a link instead of a button, such as to open the record of a row. With `isNewTab`, say so in the name.
- `id`: Such as to move the focus to the control.

## Do

Use `label` when there is room.

## Avoid

An icon whose meaning is not obvious without text.
