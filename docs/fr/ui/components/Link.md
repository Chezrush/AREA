# Link

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Link.md).

Une navigation isolée, par exemple dans une liste ou sous un formulaire. C'est une boîte d'au moins 44 px : elle ne passe pas à la ligne au milieu d'une phrase.

## Utilisation

```tsx
<Link href="/services">{t('nav.services')}</Link>
```

## Props

- `href, children` : Adresse et contenu.
- `icon` : avant le texte, par exemple une flèche de retour.
- `external, newTabLabel` : Ouvre un nouvel onglet ; le libellé le dit et devient obligatoire.
- `isInline` : Un lien dans une phrase, qui garde la hauteur de la ligne.

## À faire

Un texte qui dit où mène le lien.

## À éviter

« Cliquez ici » ; un lien pour lancer une action (utiliser `Button`).

## Écart avec la Passation

La Passation cite un état « visité » sans le dessiner : il n'y a pas de style pour un lien visité.
