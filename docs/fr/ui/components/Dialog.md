# Dialog

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Dialog.md).

Une question ou un court formulaire par-dessus la page.

## Utilisation

```tsx
<Dialog isOpen={open} onOpenChange={setOpen} title={t('delete.title')} isDanger actions={actions} />
```

## Props

- `isOpen, onOpenChange` : Le parent sait s’il est ouvert.
- `title, icon, children` : Contenu. L’icône est dessinée dans une goutte, grenadine pour un danger.
- `actions` : Les boutons.
- `color` : Couleur de cette goutte quand celle par défaut ne convient pas, comme curaçao pour une invitation.
- `size` : `sm` (défaut, 560 px), `md` (600 px), `lg` (640 px), `xl` (720 px) ou `xxl` (820 px).
- `isDanger` : `alertdialog`, pas fermé par un clic à côté.

## Notes

Feuille en bas sous 640 px. Le focus est retenu puis rendu au déclencheur. Échap ferme aussi un dialogue de danger.
