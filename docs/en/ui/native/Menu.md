# Menu (mobile)

Commands behind one control.

## Usage

```tsx
<Menu trigger={<Button label={t('theme')} />} onAction={setTheme}
  items={[{ id: 'dark', label: t('dark'), icon: Moon, isSelected: true }]} />
```

## Props

- `trigger`: an element with `onPress`.
- `items`: `{ id, label, icon?, isDanger?, isDisabled?, isSelected? }`.
- `onAction(id)`.
- `defaultOpen`: starts open, once the trigger is laid out.

## On mobile

`isSelected` turns the menu into a choice of a setting, with a tick. Web counterpart: [`Menu`](../components/Menu.md).
