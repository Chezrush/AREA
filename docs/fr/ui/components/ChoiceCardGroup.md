# ChoiceCardGroup

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ChoiceCardGroup.md).

Un choix parmi quelques options qui demandent une explication.

## Utilisation

```tsx
<ChoiceCardGroup label={t('role')} choices={roles} columns={3} onChange={setRole} />
```

## Props

- `label, hint, error` : Libellé visible, aide sous le contrôle et message d’erreur. Le champ est invalide tant que `error` est fourni.
- `choices` : `{ id, title, description?, icon?, mark?, disabledReason? }` ; `mark` remplace l’icône, comme un Avatar.
- `columns` : 1, 2 (défaut) ou 3, empilées sur petit écran.
- `value, defaultValue, onChange` : Valeur contrôlée ou non.
- `isDisabled` : État.
- `isMarkBeside` : la `mark` de chaque carte se place à côté de son titre et de sa description.

## Notes

Nommé ChoiceCard dans la Passation. `disabledReason` remplace la description, avec un cadenas. La carte choisie est inversée.
