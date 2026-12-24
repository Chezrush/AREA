# Celebration (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Celebration.md).

La fin d’une exécution réussie : la pistache se verse sur l’écran et des gouttes éclatent.

## Utilisation

```tsx
<Celebration title={t('run.done')} description={summary} chain={<FlowChain size="lg" … />} actions={buttons} />
```

## Props

- `title` : un mot court. `description`.
- `close`, `status` (StatusBadge de type `ink`), `chain`, `actions`.
- `topInset`, `bottomInset`.

## Sur mobile

À afficher par-dessus l’écran de l’exécution. Le titre monte lettre par lettre ; c’est un en-tête annoncé sur Android à son apparition. Passer `isRippling` à la chaîne. Le contenu défile quand il ne tient pas. Avec les animations réduites tout est en place d’emblée.
