# Sheet (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Sheet.md).

Un panneau qui vient du bas.

## Utilisation

```tsx
<Sheet isOpen={isOpen} onOpenChange={setOpen} title={t('spaces')} closeLabel={t('close')}>{rows}</Sheet>
```

## Props

- `isOpen`, `onOpenChange`, `title`, `closeLabel`, `children`.
- `size` : `auto` (défaut), `full`.
- `header` : remplace le titre visible, qui nomme toujours la feuille.
- `preview` : au-dessus du titre, alors écrit plus grand.

## Sur mobile

La poignée est le bouton de fermeture ; le bouton retour, le geste d'échappement et un appui à côté ferment aussi. Équivalent web : [`Sheet`](../components/Sheet.md).
