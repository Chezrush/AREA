# StepConnector

> Traduction. La référence est la [page anglaise](../../../en/ui/components/StepConnector.md).

Le trait vertical entre deux étapes.

## Utilisation

```tsx
<StepConnector onInsert={insert} insertLabel={t('builder.insert')} />
```

## Props

- `branch` : Mot de la branche qui commence.
- `onInsert, insertLabel` : Bouton d’insertion.
- `isLive` : L’exécution passe ici.

## Notes

Le coude entre les deux branches d’une condition relève de la mise en page du builder.
