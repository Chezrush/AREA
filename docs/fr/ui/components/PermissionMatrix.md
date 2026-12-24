# PermissionMatrix

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PermissionMatrix.md).

Ce que chaque rôle peut faire, permission par permission.

## Utilisation

```tsx
<PermissionMatrix label={t('matrix')} permissionLabel={t('permission')} roles={roles} groups={groups}
  yesLabel={t('yes')} noLabel={t('no')} />
```

## Props

- `label, permissionLabel`.
- `roles` : `{ id, label, icon? }` ; `icon` est dessinée au-dessus du nom du rôle.
- `groups` : `{ label?, permissions: { id, label, roles } }` ; un groupe sans libellé n’a pas de ligne de titre.
- `yesLabel, noLabel`.
- `variant` : `admin` (défaut) répond oui par une pastille en toutes lettres ; `app` par un cercle coché, et écrit les permissions en encre forte.

## Notes

Lecture seule. Le tableau défile horizontalement et la boîte peut recevoir le focus pour défiler au clavier.
