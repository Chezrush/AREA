# ToolButton (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ToolButton.md).

Une commande discrète pour les barres et les lignes, souvent une icône seule.

## Utilisation

```tsx
<ToolButton icon={Trash2} aria-label={t('areas.delete')} onPress={remove} />
```

## Props

- `icon`, `onPress`, `isDisabled`.
- `label` (visible) ou `aria-label` (icône seule) : exactement l'un des deux.

## Sur mobile

La cible fait 48 dp sur Android et 44 pt ailleurs. Équivalent web : [`ToolButton`](../components/ToolButton.md).
