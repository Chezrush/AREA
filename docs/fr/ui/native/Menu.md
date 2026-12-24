# Menu (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Menu.md).

Des commandes derrière un contrôle.

## Utilisation

```tsx
<Menu trigger={<Button label={t('theme')} />} onAction={setTheme}
  items={[{ id: 'dark', label: t('dark'), icon: Moon, isSelected: true }]} />
```

## Props

- `trigger` : un élément avec `onPress`.
- `items` : `{ id, label, icon?, isDanger?, isDisabled?, isSelected? }`.
- `onAction(id)`.
- `defaultOpen` : démarre ouvert, dès que le déclencheur est placé.

## Sur mobile

`isSelected` fait du menu le choix d'un réglage, avec une coche. Équivalent web : [`Menu`](../components/Menu.md).
