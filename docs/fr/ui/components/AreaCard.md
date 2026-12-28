# AreaCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/AreaCard.md).

Un AREA dans une liste, comme un grand bloc de son sirop avec des coulures dessous. `AreaStack` empile les blocs.

## Utilisation

```tsx
<AreaStack label={t('areas.all')}>
  {areas.map((area) => (
    <AreaCard key={area.id} name={area.name} href={`/areas/${area.id}`} chain={<FlowChain … />} />
  ))}
</AreaStack>
```

## Props

- `name, href` : Titre et son lien.
- `chain` : Un FlowChain.
- `status, meta` : StatusBadge et dernière exécution.
- `actions` : Switch ou Menu.
- `tone` : Sirop de l’AREA. Mandarine par défaut.
- `isPaused` : Le bloc est tari ; ajouter aussi un état en mots.
- `needsAction` : Le bloc passe en grenadine, même en pause.
- `description, services` : Ce que fait l’AREA, et ses services en mots.
- `notice, callToAction` : Pourquoi une action est attendue, et le bouton qui la fait.
- `level` : Niveau du titre, 3 par défaut. `linkId` : Identifiant de son lien, par exemple pour y placer le focus.

`AreaStack` prend `label`, qui nomme la liste, et des éléments `AreaCard` avec une clé comme enfants.

## Notes

Le titre est un `h3` : à placer sous un `h2`. Les colonnes suivent la largeur du bloc, pas celle de la fenêtre. Les coulures sont décoratives, et le dernier bloc d’une pile n’en a pas.
