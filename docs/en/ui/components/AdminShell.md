# AdminShell

The frame of every back-office page: environment bar, navigation and page.

## Usage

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

- `environment`: `{ env, label }`, shown as a badge under the logo and its tag.
- `brand, brandTag`: the logo and the word beside it.
- `navLabel, groups, current`: the pages, under headings, with an optional count. An item with `newTabLabel` leads outside: it opens in a new tab and shows it. A group may add `sections` under smaller headings, and an `action` (`{ label, href }`), a link at the end of its heading.
- `search`: `{ label, shortcut?, onPress }`, opens a CommandPalette, on a press and on Cmd+K or Ctrl+K.
- `externalLink`: `{ label, href, newTabLabel }`.
- `account`: `{ name, detail, initials, signOutLabel, onSignOut }`.
- `menuLabel, closeMenuLabel`: names of the menu button.
- `isMenuDefaultOpen`: starts with the menu of a narrow screen open.

## Notes

Under 900 px the navigation is a menu behind a button, and the page is hidden while it is open. The shell listens to Cmd+K and Ctrl+K itself and calls `search.onPress`, except when the keys come from inside a dialog. `shortcut` is only the text shown.

It also sets the size of the page title of the back-office, smaller than the one of the application.
