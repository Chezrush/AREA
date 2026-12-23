# Dialog

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Dialog.md).

Une question ou un court formulaire par-dessus la page.

## Utilisation

```tsx
<Dialog isOpen={open} onOpenChange={setOpen} title={t('delete.title')} isDanger actions={actions} />
```

## Props

- `isOpen, onOpenChange` : Le parent sait s’il est ouvert.
- `title, icon, children` : Contenu.
- `actions` : Les boutons.
- `size` : `sm` (défaut) ou `md`.
- `isDanger` : `alertdialog`, pas fermé par un clic à côté.

## Notes

Feuille en bas sous 640 px. Le focus est retenu puis rendu au déclencheur. Échap ferme aussi un dialogue de danger.
