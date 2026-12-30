# Switch (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Switch.md).

Un marche ou arrêt immédiat.

## Utilisation

```tsx
<Switch label={t('areas.enable', { name })} isSelected={isActive} onChange={setActive} />
```

## Props

- `label` : dit ce qui est activé.
- `showLabel` : l'écrit à côté de la commande.
- `isSelected`, `defaultSelected`, `onChange`, `isDisabled`.

## Sur mobile

68 sur 44 dans une cible de 48 dp sur Android, dessiné ici et non l'interrupteur du système : le bouton s'étire comme une goutte, et saute quand le mouvement est réduit. Équivalent web : [`Switch`](../components/Switch.md).
