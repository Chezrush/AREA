# StatusBadge

> Traduction. La référence est la [page anglaise](../../../en/ui/components/StatusBadge.md).

L’état d’un AREA, d’une exécution ou d’une connexion, en icône et en mot.

## Utilisation

```tsx
<StatusBadge {...runStatus[run.state]} label={t(`run.state.${run.state}`)} />
```

## Props

- `kind` : `ok`, `bad`, `warn`, `live`, `neutral`, `ink`.
- `icon, label` : Tous deux obligatoires.
- `runStatus` : Apparence et icône de chacun des huit états d’exécution de l’API.

## Notes

Un badge qui change pendant que la page est ouverte doit être dans une zone `role="status"`.
