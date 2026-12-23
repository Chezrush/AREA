# Sheet

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Sheet.md).

Un panneau qui monte du bas.

## Utilisation

```tsx
<Sheet isOpen={open} onOpenChange={setOpen} title={t('filters')} closeLabel={t('close')}>…</Sheet>
```

## Props

- `isOpen, onOpenChange` : Le parent sait s’il est ouvert.
- `title, closeLabel, children` : Contenu.
- `size` : `auto` (défaut) ou plein écran `full`.

## Notes

Les crans et le glissement de la Passation sont des comportements natifs, non écrits sur le web.
