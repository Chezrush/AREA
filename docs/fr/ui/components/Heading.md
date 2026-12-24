# Heading

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Heading.md).

Un titre : le niveau donne la structure, la taille seulement l'apparence.

## Utilisation

```tsx
<Heading level={1}>{t('areas.title')}</Heading>
```

## Props

- `level` : 1 à 6, la place dans le plan de la page.
- `size` : `hero`, `page`, `banner`, `section`, `message` (une carte qui dit une seule chose), `card` (affiche), `title`, `subtitle` ; par défaut suit le niveau.

## À faire

Un seul niveau 1 par page, aucun niveau sauté.

## À éviter

Un niveau choisi pour sa taille.

## Écart avec la Passation

Absent de l'inventaire de la Passation : ajouté pour les titres affiche.
