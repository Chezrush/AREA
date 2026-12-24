# ProviderLogo

Le logo officiel d'un fournisseur sur un disque clair, lisible dans les deux thèmes.

## Utilisation

```tsx
<ProviderLogo provider="github" label="GitHub" />
```

## Propriétés

- `provider` : `google`, `discord`, `spotify`, `github`, `twitch`, `microsoft` ou `gmail`.
- `size` : `sm`, `md` (par défaut), `lg`.
- `label` : nomme le fournisseur quand aucun texte à côté du logo ne le fait ; sans lui le logo est décoratif.

## Notes

Les fichiers et leurs sources sont dans `packages/ui-tokens/logos/`. Ne jamais recolorer ni redessiner un logo.
