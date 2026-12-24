# PermissionMatrix

What each role can do, permission by permission.

## Usage

```tsx
<PermissionMatrix label={t('matrix')} permissionLabel={t('permission')} roles={roles} groups={groups}
  yesLabel={t('yes')} noLabel={t('no')} />
```

## Props

- `label, permissionLabel`.
- `roles`: `{ id, label }`.
- `groups`: `{ label, permissions: { id, label, roles } }`.
- `yesLabel, noLabel`.

## Notes

Read only. It scrolls sideways, and the box can be focused to scroll with the keyboard.
