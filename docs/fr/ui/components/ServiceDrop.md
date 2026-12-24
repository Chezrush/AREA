# ServiceDrop

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ServiceDrop.md).

La marque d’un service.

## Utilisation

```tsx
<ServiceDrop mark="Gm" color="grenadine" />
```

## Props

- `mark` : Deux lettres.
- `provider` : dessine le logo officiel à la place des lettres, sur une goutte claire.
- `color` : `off` (défaut), `mandarine`, `curacao`, `litchi`, `pistache`, `grenadine`, `orgeat`, `cassis`.
- `size` : `sm`, `md` (défaut), `lg`.
- `icon` : Remplace les lettres.
- `isLive` : la goutte tremble, son étape est en cours.
- `size="hero"` : Le signe en tête d’une carte, avec une icône plus grande.
- `size="xl"` : Le portrait d’une personne sur son profil.

## Notes

Les logos officiels des fournisseurs viennent de `provider`, dessinés sans modification ; voir la page Logos de Storybook.
