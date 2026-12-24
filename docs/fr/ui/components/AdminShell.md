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

- `environment` : `{ env, label }`.
- `brand, brandTag` : le logo et le mot à côté.
- `navLabel, groups, current` : les pages, sous des intertitres, avec un compte facultatif. Un élément avec `newTabLabel` mène à l’extérieur : il s’ouvre dans un nouvel onglet et le montre. Un groupe peut ajouter des `sections` sous des intertitres plus petits.
- `search` : `{ label, shortcut?, onPress }`, ouvre une CommandPalette.
- `externalLink` : `{ label, href, newTabLabel }`.
- `account` : `{ name, detail, initials, signOutLabel, onSignOut }`.
- `menuLabel, closeMenuLabel` : noms du bouton de menu.

## Notes

Sous 900 px la navigation est un menu derrière un bouton, et la page est masquée tant qu’il est ouvert. Le cadre n’écoute pas le raccourci : c’est à l’application de le faire.

Elle fixe aussi la taille du titre de page du back-office, plus petite que celle de l’application.
