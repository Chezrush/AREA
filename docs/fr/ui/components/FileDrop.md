# FileDrop

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FileDrop.md).

Une zone qui reçoit un fichier, et `FileSummary` pour le fichier choisi.

## Utilisation

```tsx
<FileDrop label="Drop a file" hint="or click" accept={['.json']} onSelect={read} />
```

## Props

- `label`, `hint`, `accept`, `onSelect` : la zone.
- `FileSummary` : `name`, `detail`, `isInvalid` avec `invalidLabel`.
- `FileButton` : `label`, `accept`, `onSelect`, un bouton qui ouvre le sélecteur de fichier.

## Notes

Le fichier peut être choisi au clavier. Le serveur le vérifie de nouveau.

`accept` vaut aussi pour un fichier déposé ; un fichier refusé va à `onReject` pour que l’écran dise pourquoi.
