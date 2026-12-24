# ServerSummary (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ServerSummary.md).

Ce qui a été trouvé à l'adresse d'un serveur.

## Utilisation

```tsx
<ServerSummary title={t('server.found', { count })} services={services} />
```

## Props

- `title`.
- `services` : `{ mark, name, color }`.

## Sur mobile

Les gouttes sont décoratives ; les noms sont écrits dessous. Le reste de l'écran est un `HeroPanel`, un `StatusBadge` et un `TextField`.

Chaque service accepte aussi `provider`, pour son logo officiel.
