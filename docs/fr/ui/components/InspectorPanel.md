# InspectorPanel

> Traduction. La référence est la [page anglaise](../../../en/ui/components/InspectorPanel.md).

Les réglages de l’étape choisie : un panneau latéral, une feuille en bas sous 900 px.

## Utilisation

```tsx
<InspectorPanel title="Condition" onClose={close} closeLabel="Close">…</InspectorPanel>
```

## Props

- `title`, `subtitle`, `mark`, `children`.
- `onClose` avec `closeLabel`.
- `onBack` avec `backLabel` : Une flèche de retour vers l’écran précédent du panneau.

## Notes

Ce n’est pas une modale : la chaîne reste utilisable. Déplacez le focus vers lui quand une étape est choisie au clavier.
