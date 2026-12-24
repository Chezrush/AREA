# StatTile

> Traduction. La référence est la [page anglaise](../../../en/ui/components/StatTile.md).

Un grand nombre qui mène à ce qu’il compte.

## Utilisation

```tsx
<StatTile badge={badge} value="18 204" linkLabel={t('seeRuns')} href="/runs" />
```

## Props

- `badge` : nomme ce qui est compté.
- `value` : déjà formatée.
- `linkLabel, href` : ensemble, ou aucun des deux pour un nombre qui ne mène nulle part.

## Notes

Avec une adresse, toute la tuile est un seul lien.
