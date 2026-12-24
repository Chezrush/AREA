# BuilderCanvas

> Traduction. La référence est la [page anglaise](../../../en/ui/components/BuilderCanvas.md).

La surface du builder : déclencheur, au plus une condition à deux branches, réactions.

## Utilisation

```tsx
<BuilderCanvas label="Steps" words={…} trigger={<BuilderStep isTrigger … />} steps={reactions} onInsert={insert} … />
```

## Props

- `label`, `words` (`when`, `condition`, `reactions`).
- `trigger`, `hasTrigger`, `condition`, `steps` (`{ id, node, run? }`), `placeholder`.
- `otherwise` : `{ yesLabel, label, steps, placeholder }`, quand la condition est réelle.
- `endLabel`, `insertLabel`, `addLabel`, `onInsert(branch, index)`.
- `bar` (AppBar), `panel` (InspectorPanel).

## Notes

Chaque contrôle est un bouton atteint dans l’ordre de la chaîne. Sous 900 px les branches s’empilent. La réorganisation passe par les outils de BuilderStep, pas par glisser-déposer.

Avec une condition, il n’y a pas de « + » entre le déclencheur et elle : la première réaction s’insère sous la condition. Le `run` de la première étape d’une branche colore ce qui y mène.

Sans panneau, la chaîne est centrée.
