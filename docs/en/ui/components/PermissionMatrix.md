# PermissionMatrix

What each role can do, permission by permission.

## Usage

```tsx
<PermissionMatrix label={t('matrix')} permissionLabel={t('permission')} roles={roles} groups={groups}
  yesLabel={t('yes')} noLabel={t('no')} />
```

## Props

- `label, permissionLabel`.
- `roles`: `{ id, label, icon? }`; `icon` is drawn above the name of the role.
- `groups`: `{ label?, permissions: { id, label, roles } }`; a group without a label has no heading line.
- `yesLabel, noLabel`.
- `variant`: `admin` (default) answers yes with a badge in words; `app` with a ticked circle, and writes the permissions in strong ink.

## Notes

Read only. It scrolls sideways, and the box can be focused to scroll with the keyboard.
