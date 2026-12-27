# Button

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Button.md).

La commande principale d'une action, ou d'une navigation à mettre en avant.

## Utilisation

```tsx
<Button label={t('areas.create')} icon={Plus} onPress={create} />
```

## Props

- `label` : Texte visible.
- `variant` : `primary` (défaut), `ink`, `line`, `soft`, `danger`, `cassis`, `quiet`
  (les mots et une icône sans fond, à côté d’un autre bouton).
- `size` : `md` (défaut, 60 px) ou `sm` (46 px).
- `isFullWidth` : Prend toute la largeur, comme le bouton d’envoi d’un formulaire.
- `icon, iconPosition` : Une icône Lucide, au début (`start`, défaut) ou à la fin (`end`).
- `href` : Rend un lien qui a l'apparence d'un bouton.
- `onPress, type` : Action, et type HTML (`button` par défaut).
- `isDisabled, isPending, pendingLabel` : États ; un bouton désactivé garde ses couleurs, estompées : dire pourquoi à côté avec `DisabledWithReason` ; `pendingLabel`, obligatoire avec `isPending`, est annoncé pendant l'attente. Un formulaire peut encore être envoyé avec Entrée pendant ce temps : son `onSubmit` doit s'en protéger.
- `variant="cassis"` : Une pastille sombre pour un bouton sur un sirop, la même dans les deux thèmes.
- `aria-label` : Lu à la place du libellé, pour distinguer des boutons semblables. Il doit contenir le libellé.

## À faire

Un seul bouton `primary` par vue ; un libellé qui commence par un verbe.

## À éviter

Deux boutons `primary` côte à côte ; `danger` pour ce qui peut s'annuler.

## Apparence

Une pilule qui s’enfonce sous le doigt puis rebondit, et se soulève un peu sous le pointeur ; rien ne bouge quand les animations sont réduites. `primary` est mandarine, `danger` grenadine, `line` prend la couleur du texte autour pour rester lisible sur un sirop.
