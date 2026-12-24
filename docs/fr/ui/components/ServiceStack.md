# ServiceStack

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ServiceStack.md).

Les services d’un même enregistrement, qui se chevauchent, dans une cellule ou une ligne.

## Utilisation

```tsx
<ServiceStack label={t('services', { names })} services={[{ id: 'gm', mark: 'Gm', color: 'grenadine' }]} />
```

## Props

- `label` : les noms des services, lus à la place des gouttes.
- `services` : `id`, `mark` et `color?` de chacun.

## Notes

Pour la chaîne d’un AREA, dont l’ordre compte, utiliser `FlowChain`.

Chaque service accepte aussi `provider`, qui dessine son logo officiel à la place des lettres.
