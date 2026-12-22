# ToolButton

A quiet control for toolbars and rows, often an icon alone. It covers the "IconButton" need.

## Usage

```tsx
<ToolButton icon={Trash2} aria-label={t('areas.delete')} onPress={remove} />
```

## Props

- `icon`: A Lucide icon.
- `label or aria-label`: Exactly one: visible text, or the name of the icon.
- `onPress, isDisabled`: Action and state.

## Do

Use `label` when there is room.

## Avoid

An icon whose meaning is not obvious without text.
