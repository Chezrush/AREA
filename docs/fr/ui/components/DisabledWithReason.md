# DisabledWithReason

> Traduction. La référence est la [page anglaise](../../../en/ui/components/DisabledWithReason.md).

Un contrôle désactivé avec la raison écrite à côté.

## Utilisation

```tsx
<DisabledWithReason reason={t('areas.connectFirst')}>
  {(id) => <Button label={t('enable')} isDisabled aria-describedby={id} />}
</DisabledWithReason>
```

## Props

- `reason` : Pourquoi, et ce qui le rendrait utilisable.
- `children` : Fonction qui rend le contrôle avec l’identifiant de la raison.
- `isFullWidth` : le contrôle prend toute la largeur.

## Notes

La tabulation n’atteint pas un bouton désactivé : garder la raison visible, jamais dans une infobulle.
