# RichField

> Traduction. La référence est la [page anglaise](../../../en/ui/components/RichField.md).

Un champ de texte qui contient aussi des valeurs tirées des étapes précédentes, chacune affichée par une `ValuePill`.

## Utilisation

```tsx
<RichField label={t('message')} value={parts} onChange={setParts} references={values} missingLabel={t('missingValue')} ref={field} isMultiline />
```

## Props

- `label, hint, error` : libellé visible, aide sous le contrôle et message d’erreur.
- `value, onChange` : un tableau de morceaux, chacun une chaîne ou `{ ref }`. Contrôlé uniquement.
- `references` : `{ [id]: { label, mark?, error? } }`, l’affichage de chaque référence.
- `missingLabel` : lu après une pilule dont la référence est inconnue ou en erreur.
- `ref` : donne `insert(id)`, qui place une valeur au curseur.
- `labelAction` : un contrôle au bout de la ligne du libellé, comme « Insérer une valeur ».
- `placeholder, isMultiline, isDisabled`.

## Notes

Une pilule compte comme un caractère pour le clavier : Retour arrière la retire entière. Coller n’apporte jamais de balisage (le glisser-déposer est ignoré). La valeur est une donnée : rien n’y est évalué. La saisie repose sur `contenteditable` : elle doit être vérifiée dans de vrais navigateurs et avec un lecteur d’écran ; les tests unitaires tournent dans jsdom.
