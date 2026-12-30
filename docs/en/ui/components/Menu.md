# Menu

Commands behind one control.

## Usage

```tsx
<Menu trigger={<ToolButton icon={Ellipsis} aria-label={t('actions')} />} items={items} onAction={run} />
```

## Props

- `trigger`: Names the menu.
- `items`: `{ id, label, icon?, isDanger?, isDisabled? }`.
- `onAction`: Receives the id.
- `groups`: `{ id, label, items }`, commands under a title, after `items`.

## Notes

To choose a value, use Select. Added to the handover inventory.
