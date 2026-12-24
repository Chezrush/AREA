# RunList

> Traduction. La référence est la [page anglaise](../../../en/ui/components/RunList.md).

Des exécutions ou des AREA en lignes sur une même surface, avec `RunRow`.

## Utilisation

```tsx
<RunList title="Today"><RunRow time="14:32" title="…" subtitle="…" href="/runs/1" /></RunList>
```

## Props

- `title` ou `label`, `children`.
- `RunRow` : `title`, `subtitle`, `time`, `chain`, `status`, `detail`, `href`.
- `isDivided` : Un trait entre les lignes. Sans chaîne, le statut d’une ligne est à son extrémité.

## Notes

La chaîne est masquée dans une liste étroite : ni le titre ni le sous-titre ne doivent en dépendre. Une ligne cliquable ne contient aucun autre contrôle.
