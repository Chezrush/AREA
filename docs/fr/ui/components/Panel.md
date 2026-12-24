# Panel

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Panel.md).

Une partie de page sous son propre titre.

## Utilisation

```tsx
<Panel title={t('identity')}>{content}</Panel>
```

## Props

- `title`, `level` (2 par défaut, ou 3).
- `size` : `poster` est le panneau plus aéré de l’application (profil, réglages, membres), avec un titre plus grand ; `default` est celui du back-office.
- `isBare` : sans surface, pour une partie titrée dont le contenu apporte la sienne, par exemple une `DataTable`.
- `actions` : contrôles au bout de la ligne du titre.
- `tone` : `danger` trace un contour rouge, par exemple autour d’un incident ; `grenadine` remplit le
  panneau de ce sirop, par exemple autour d’un service à reconnecter.
- `eyebrow` : une ligne au-dessus du titre, par exemple des badges et une date.
- `leading` : avant le titre et le contenu, par exemple une `ServiceDrop` ; les actions terminent alors la rangée.
- `href` : tout le panneau est un seul lien ; il ne contient alors aucun autre contrôle.
- `subtitle` : une ligne sous le titre. Avec `leading`, le contenu prend alors toute la largeur sous cet en-tête.

## Notes

Une région nommée par son titre. Utiliser `Card` pour une surface sans titre.
