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

## Notes

Encre quand allumé, jamais l’accent : il est réservé à l’activité. Les états « en cours » et « erreur » de la Passation ne sont pas écrits.
