# StepChain

> Traduction. La référence est la [page anglaise](../../../en/ui/components/StepChain.md).

Les étapes d’un AREA, en lecture seule, une carte après l’autre.

## Utilisation

```tsx
<StepChain label={t('chain')} steps={steps} />
```

## Props

- `label` : nom de la liste.
- `steps` : `{ id, mark, title, subtitle, position?, status?, isTrigger?, note? }` ; `mark` est un `ServiceDrop`, `note` s’écrit sous la carte. `status` est un `StatusBadge` en fin de carte, par exemple pour dire si l’étape est prête. `isTrigger` donne à la carte, et au lien en dessous, la couleur du produit.

## Notes

Pour modifier une chaîne, utiliser `BuilderStep` ; pour montrer ce qu’une exécution a fait, `RunTimeline`.
