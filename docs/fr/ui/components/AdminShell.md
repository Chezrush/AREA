# AdminShell

> Traduction. La référence est la [page anglaise](../../../en/ui/components/AdminShell.md).

Le cadre de toutes les pages du back-office : barre d’environnement, navigation et page.

## Utilisation

```tsx
<AdminShell
  environment={{ env: 'production', label: t('env.production') }}
  brand={<Link href="/"><Logo /></Link>}
  brandTag={t('admin')}
  navLabel={t('nav')}
  groups={groups}
  current="users"
  search={{ label: t('search'), shortcut: '⌘ K', onPress: openPalette }}
  account={account}
  menuLabel={t('menu.open')}
  closeMenuLabel={t('menu.close')}
>
  {page}
</AdminShell>
```

## Props

- `environment` : `{ env, label }`, affiché en badge sous le logo et son tag.
- `brand, brandTag` : le logo et le mot à côté.
- `navLabel, groups, current` : les pages, sous des intertitres, avec un compte facultatif. Un élément avec `newTabLabel` mène à l’extérieur : il s’ouvre dans un nouvel onglet et le montre. Un groupe peut ajouter des `sections` sous des intertitres plus petits, et une `action` (`{ label, href }`), un lien au bout de son intertitre.
- `search` : `{ label, shortcut?, onPress }`, ouvre une CommandPalette, à l’appui et avec Cmd+K ou Ctrl+K.
- `externalLink` : `{ label, href, newTabLabel }`.
- `account` : `{ name, detail, initials, signOutLabel, onSignOut }`.
- `menuLabel, closeMenuLabel` : noms du bouton de menu.
- `isMenuDefaultOpen` : démarre avec le menu d’un écran étroit ouvert.

## Notes

Sous 900 px la navigation est un menu derrière un bouton, et la page est masquée tant qu’il est ouvert. Le cadre écoute lui-même Cmd+K et Ctrl+K et appelle `search.onPress`, sauf quand les touches viennent d’une boîte de dialogue. `shortcut` n’est que le texte affiché.

Elle fixe aussi la taille du titre de page du back-office, plus petite que celle de l’application.
