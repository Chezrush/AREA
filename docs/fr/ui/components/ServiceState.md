# ServiceState

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ServiceState.md).

Un service et son état dans une petite pastille, par exemple chaque accès en cours de révocation
pendant la suppression d’un compte.

## Utilisation

```tsx
<ServiceState drop={<ServiceDrop mark="Gh" color="cassis" />} name="GitHub" status={badge} />
```

## Props

- `drop` : une `ServiceDrop`, affichée en petit.
- `name` : le nom du service.
- `status` : un `StatusBadge`.

## Notes

L’état est écrit dans le badge : il n’est jamais porté par la seule couleur.
