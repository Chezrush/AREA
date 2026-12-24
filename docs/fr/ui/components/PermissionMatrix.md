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
- `roles` : `{ id, label }`.
- `groups` : `{ label, permissions: { id, label, roles } }`.
- `yesLabel, noLabel`.

## Notes

Lecture seule. Le tableau défile horizontalement et la boîte peut recevoir le focus pour défiler au clavier.
