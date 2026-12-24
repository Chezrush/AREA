# ApprovalCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ApprovalCard.md).

Une action grave qu’une seconde personne doit accepter.

## Utilisation

```tsx
<ApprovalCard title={title} status={<StatusBadge kind="warn" icon={Hourglass} label={t('pending')} />}
  facts={facts} meta={who} actions={buttons} />
```

## Props

- `title, icon?` : l’action.
- `status` : un StatusBadge (en attente, approuvée, refusée, expirée).
- `facts?` : ce qu’elle fera.
- `summary?` : où en est la demande, en une phrase forte, une fois tranchée.
- `meta` : qui l’a demandée, quand et pourquoi.
- `actions?` : boutons ou lien.

## Notes

Pour sa propre demande, placer le bouton d’approbation dans `DisabledWithReason`.
