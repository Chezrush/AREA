# SpaceSwitcher

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SpaceSwitcher.md).

Dit dans quel espace on travaille et permet d’en changer.

## Utilisation

```tsx
<SpaceSwitcher label="Change space" spaces={spaces} current="me" onSelect={go} personalLabel="Personal" teamsLabel="Teams" />
```

## Props

- `label`, `spaces`, `current`, `onSelect`. Un espace peut donner un `summary`, écrit sur le bouton à la place de son `detail`.
- `personalLabel`, `teamsLabel`.
- `createLabel` avec `onCreate`.
- `isCompact` : une pilule pour une barre du haut.
- `isAdaptive` : suit le SideNav qui le contient : carte, avatar seul sur le rail, pilule sur téléphone.

## Notes

Un menu avec l’espace courant coché dans son groupe.

`separator` (« : » par défaut) est la ponctuation entre le libellé et le nom de l’espace, à la lecture ; elle vient des traductions.
