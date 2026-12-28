# SideNav

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SideNav.md).

La navigation principale de l’application web.

## Utilisation

```tsx
<SideNav label={t('nav')} header={<Logo />} items={items} current="areas" />
```

## Props

- `label` : Nomme la zone.
- `items` : `{ id, label, icon, href, count? }`.
- `current` : Page affichée (`aria-current`).
- `header` : Au-dessus des liens, comme le Logo ; à gauche de la barre du haut sur téléphone.
- `switcher` : sous l’en-tête, comme un `SpaceSwitcher` avec `isAdaptive`.
- `secondaryItems` : Liens à part des principaux, comme les réglages : en bas, ou en icônes dans la barre du haut.
- `account` : `{ name, detail?, initials, src?, href }`, la personne connectée. Seul l’avatar s’affiche dans le rail et sur téléphone.
- `account.isCurrent` : La page du compte est la page courante.
- `isInside` : La page affichée est à l’intérieur de `current`, comme une fiche de sa liste (`aria-current="true"`).
- `account.panel` : À la place de `href`, une fonction qui reçoit `close` et rend le contenu d’un panneau, comme la langue et la déconnexion.

## Notes

Colonne pleine hauteur à partir de 1100 px, rail de 96 px à partir de 768 px, et sous 768 px une barre du haut avec un dock fixé en bas. L’appelant place la page à côté de la colonne (sous la barre sur téléphone) et garde 132 px libres sous son contenu sur téléphone. Aucun ancêtre ne doit avoir de `transform`, `filter` ou `backdrop-filter`, qui retiendrait le dock à l’intérieur. Les groupes du back-office ne sont pas écrits.
