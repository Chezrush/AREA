# AreaCard (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/AreaCard.md).

Un AREA dans une liste, comme un bloc de son sirop avec des coulures dessous. `AreaStack` empile les blocs.

## Utilisation

```tsx
<AreaStack label={t('areas.all')}>
  {areas.map((area) => (
    <AreaCard key={area.id} name={area.name} onPress={() => open(area)} chain={<FlowChain … />} />
  ))}
</AreaStack>
```

## Props

- `name`, `onPress` : le titre ; appuyer dessus ouvre l’AREA. `onPress` remplace le `href` du web.
- `chain` : un FlowChain. `status`, `meta` : un StatusBadge et la dernière exécution. `actions` : un Switch ou un bouton de menu.
- `tone` : sirop de l’AREA, mandarine par défaut. `isPaused` : le bloc est tari ; le dire aussi en mots. `needsAction` : le bloc passe en grenadine, même en pause.
- `description`, `services`, `notice`, `callToAction` : comme sur le web.
- `AreaStack` : `label` nomme la liste, les enfants sont des `AreaCard` avec une clé, `isStale` estompe ce qui date de la dernière connexion (le dire aussi dans un Notice).

## Sur mobile

La couleur se verse depuis l’interrupteur et s’y retire ; les coulures gonflent lentement ; le bloc s’écrase un peu sous le doigt. Rien ne bouge quand les animations sont réduites. Le dernier bloc d’une pile n’a pas de coulures. Équivalent web : [`AreaCard`](../components/AreaCard.md).

Les gouttes tombent une fois quand le bloc se remplit.
