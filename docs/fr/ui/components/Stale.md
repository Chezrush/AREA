# Stale

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Stale.md).

Ce qui était à l’écran quand la connexion a été perdue : estompé, ses contrôles désactivés.

## Utilisation

```tsx
<Notice kind="warning" title={t('offline.title')} body={t('offline.body')} action={retry} />
<Stale isStale={!isOnline}>{content}</Stale>
```

## Props

- `isStale` : estompe le contenu et désactive ses contrôles de formulaire natifs.
- `children` : Le contenu, en colonne avec l’écart des sections d’une page.

## Notes

Le contenu reste lisible, liens compris. Les contrôles qui ne sont pas des éléments de formulaire natifs ne sont pas désactivés. La raison s’écrit en dehors, avec un `Notice`.
