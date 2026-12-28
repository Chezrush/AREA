# Disclosure

Une partie que le lecteur ouvre quand il en a besoin, comme l'erreur brute d'une étape échouée.

## Utilisation

```tsx
<Disclosure title={t('technicalDetails')}>
  <pre>{error}</pre>
</Disclosure>
```

## Propriétés

- `title` : ce qui est masqué.
- `defaultExpanded` : ouvert au départ. Fermé par défaut.
- `level` : niveau du titre dans la page, 3 par défaut.
- `onExpandedChange` : prévenu à l’ouverture et à la fermeture, par exemple pour ne charger le contenu qu’à ce moment.

## Remarques

Le titre est un bouton qui dit si la partie est ouverte. Ne pas masquer ce dont le lecteur a besoin pour agir.
