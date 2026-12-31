# Button (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Button.md).

La commande principale d'une action, ou d'une navigation à mettre en avant.

## Utilisation

```tsx
<Button label={t('areas.create')} icon={Plus} onPress={create} />
```

## Props

- `label` : texte visible.
- `detail` : une précision plus légère après le libellé.
- `aria-label` : le nom lu à la place du libellé, quand plusieurs boutons ont le même. Il contient le libellé.
- `variant` : `primary` (défaut), `ink`, `line`, `soft`, `danger`, `cassis` (sombre dans les deux thèmes).
- `size` : `md` (défaut, 60) ou `sm` (46, 48 sur Android).
- `icon`, `iconPosition`, `isFullWidth`.
- `leading` : une marque avant le libellé, comme un ServiceDrop.
- `href` : ouvre une adresse, annoncé comme un lien.
- `onPress`, `isDisabled`, `isPending`, `pendingLabel` (obligatoire avec `isPending`).
- `accessibilityHint` : pourquoi le bouton est indisponible.

## Sur mobile

Pas de `type` : React Native n'a pas de formulaires. `accessibilityHint` remplace `aria-describedby`. Sur une surface colorée (`InkContext`), les boutons `ink` et `line` prennent son encre : un appel à l’action sur un sirop est cassis dans les deux thèmes. Équivalent web : [`Button`](../components/Button.md).

Un bouton en attente passe à 80 % d'opacité, pour que son texte de progression reste lisible.
