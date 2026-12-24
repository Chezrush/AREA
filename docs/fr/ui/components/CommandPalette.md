# CommandPalette

> Traduction. La référence est la [page anglaise](../../../en/ui/components/CommandPalette.md).

Chercher n’importe quoi dans le back-office et y aller, au clavier seul.

## Utilisation

```tsx
<CommandPalette isOpen={isOpen} onOpenChange={setOpen} label={t('palette')} query={query}
  onQueryChange={setQuery} groups={groups} onSelect={go} emptyLabel={t('nothing')} closeKey="Esc" closeLabel={t('close')} />
```

## Props

- `isOpen, onOpenChange`, `label`.
- `query, onQueryChange`, `groups` : déjà filtrés par l’appelant.
- `onSelect(id)`, appelé pour chaque résultat ; une commande avec un `href` est un lien, donc Cmd ou Ctrl avec Entrée l’ouvre dans un nouvel onglet.
- `emptyLabel`, `emptyDetail?` (ce que couvre la recherche, sous le libellé), `closeKey`, `closeLabel` (le bouton de fermeture sur petit écran), `footer?`.

## Notes

Le focus reste dans le champ ; les flèches choisissent, Entrée ouvre, Échap ferme.

Échap ferme tout de suite, même avec une recherche saisie.
