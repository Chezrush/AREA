# Link (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Link.md).

Une navigation isolée, dans une liste ou sous un formulaire.

## Utilisation

```tsx
<Link href={termsUrl} external newTabLabel={t('common.opensBrowser')}>{t('legal.terms')}</Link>
```

## Props

- `href`, `children`, `icon`.
- `onPress` : prend l'appui au lieu d'ouvrir `href`.
- `external`, `newTabLabel` : affiche la flèche et lit le libellé.
- `isInline` : dans un `Text`, prend la taille de la phrase, sans icône.

## Sur mobile

`onPress` est ajouté pour les écrans de l'application. `newTabLabel` est lu comme indice. Équivalent web : [`Link`](../components/Link.md).
