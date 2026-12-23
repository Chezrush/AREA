# Button

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Button.md).

La commande principale d'une action, ou d'une navigation à mettre en avant.

## Utilisation

```tsx
<Button label={t('areas.create')} icon={Plus} onPress={create} />
```

## Props

- `label` : Texte visible.
- `variant` : `primary` (défaut), `ink`, `line`, `soft`, `danger`.
- `size` : `md` (défaut, 60 px) ou `sm` (44 px).
- `icon, iconPosition` : Une icône Lucide, au début (`start`, défaut) ou à la fin (`end`).
- `href` : Rend un lien qui a l'apparence d'un bouton.
- `onPress, type` : Action, et type HTML (`button` par défaut).
- `isDisabled, isPending, pendingLabel` : États ; `pendingLabel`, obligatoire avec `isPending`, est annoncé pendant l'attente. Un formulaire peut encore être envoyé avec Entrée pendant ce temps : son `onSubmit` doit s'en protéger.

## À faire

Un seul bouton `primary` par vue ; un libellé qui commence par un verbe.

## À éviter

Deux boutons `primary` côte à côte ; `danger` pour ce qui peut s'annuler.

## Écart avec la Passation

Les tailles suivent les planches Sirop (60 et 46 px), avec 44 px pour `sm` : le jeton de la plus petite cible.
