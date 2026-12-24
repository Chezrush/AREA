# SavedViews

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SavedViews.md).

Les filtres prêts à l’emploi d’une liste, un lien chacun.

## Utilisation

```tsx
<SavedViews label={t('views')} views={views} current="all" actions={copyLink} />
```

## Props

- `label`, `views` : `{ id, label, href, count?, isSaved? }`, `current`.
- `actions` : ToolButtons en fin de ligne.

## Notes

Chaque vue a son adresse, donc se partage. Utiliser `Tabs` pour les parties d’un même sujet.

Sur téléphone, les vues restent sur une ligne qui défile et les actions passent à la ligne suivante.
