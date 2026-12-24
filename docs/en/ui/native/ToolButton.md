# ToolButton (mobile)

A quiet control for toolbars and rows, often an icon alone.

## Usage

```tsx
<ToolButton icon={Trash2} aria-label={t('areas.delete')} onPress={remove} />
```

## Props

- `icon`, `onPress`, `isDisabled`.
- `label` (visible) or `aria-label` (icon alone): exactly one.

## On mobile

The target is 48 dp on Android and 44 pt elsewhere. Web counterpart: [`ToolButton`](../components/ToolButton.md).
