# PasswordStrength

> Traduction. La référence est la [page anglaise](../../../en/ui/components/PasswordStrength.md).

La force d’un nouveau mot de passe, en quatre segments et en mots.

## Utilisation

```tsx
<PasswordStrength label="Password strength" score={3} message="Strong." />
```

## Props

- `label`, `score` (0 à 4), `message`.

## Notes

Le score est un conseil : le serveur décide du mot de passe accepté.
