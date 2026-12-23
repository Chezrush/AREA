# Tooltip

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Tooltip.md).

Le nom ou le raccourci d’un contrôle.

## Utilisation

```tsx
<Tooltip text={t('copy')}>
  <ToolButton icon={Copy} aria-label={t('copy')} />
</Tooltip>
```

## Props

- `children` : Un Button ou ToolButton.
- `text` : Indication courte.

## Notes

Absent sur écran tactile : rien d’indispensable ne s’y trouve seul. Ajouté à l’inventaire.
