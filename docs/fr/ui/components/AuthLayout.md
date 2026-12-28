# AuthLayout

> Traduction. La référence est la [page anglaise](../../../en/ui/components/AuthLayout.md).

Les pages d’une personne non connectée, et `AuthSeparator`.

## Utilisation

```tsx
<AuthLayout logo={<Logo />} title="Sign in" cardLabel="Sign in">…</AuthLayout>
```

## Props

- `logo`, `cardLabel`, `children` : toujours.
- `title`, `tagline`, `illustration`, `toolbar` : le côté affiche.
- `isTitleLarge` : un titre d’un seul mot dessiné plus grand, comme sur la page de connexion.
- `motion` : `isPaused`, `pauseLabel`, `playLabel`, `onToggle`. Un bouton rond avant l’accroche met en pause l’illustration animée (WCAG 2.2.2).
- `isCentered` : le logo et la carte seuls.
- `admin` (avec `isCentered`) : les pages du back-office hors connexion. `brandTag`, `environment`, `title`, `intro?`, `back?` et `footer?` : une carte de 460 px, la barre de couleur de l’environnement et son badge.
- `AuthSeparator` : `label`, un trait avec des mots.
- `mainId` : identifiant de la partie principale, où mène un lien « Aller au contenu ».

## Notes

Il rend le repère `main` : utilisez-le comme page entière.
