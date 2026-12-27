# Switch

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Switch.md).

Un allumage ou une extinction immédiats.

## Utilisation

```tsx
<Switch label={t('areas.enable', { name })} isSelected={enabled} onChange={toggle} />
```

## Props

- `label` : Dit ce qui est allumé.
- `showLabel` : Écrit le libellé à côté.
- `isSelected, defaultSelected, onChange, isDisabled` : Valeur et état.
- `isLabelFirst` : Place le libellé avant l’interrupteur ; seul sur sa ligne, l’interrupteur va au bout.
- `isReadOnly` : Garde l’état et le focus, par exemple pendant que le serveur répond.

## Notes

Allumé, le bouton est pistache avec une coche, sur une piste cassis. Il s’étire comme une goutte : c’est une transition de `left` et `right`, retirée quand les animations sont réduites. Les états « en cours » et « erreur » de la Passation ne sont pas écrits.
