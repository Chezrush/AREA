# SideNav

The main navigation of the web application.

## Usage

```tsx
<SideNav label={t('nav')} header={<Logo />} items={items} current="areas" />
```

## Props

- `label`: Names the landmark.
- `items`: `{ id, label, icon, href, count? }`.
- `current`: Id of the page shown (`aria-current`).
- `header`: Above the links, such as the Logo; on the left of the top bar on a phone.
- `switcher`: Under the header, such as a `SpaceSwitcher` with `isAdaptive`.
- `secondaryItems`: Links apart from the main ones, such as the settings: at the bottom, or as icons in the top bar.
- `account`: `{ name, detail?, initials, src?, href }`, the signed in person. Only the avatar shows in the rail and on a phone.
- `account.isCurrent`: The account page is the current one.
- `isInside`: The page shown is inside `current`, such as a record of its list (`aria-current="true"`).
- `account.panel`: Instead of `href`, a function that receives `close` and returns the content of a panel, such as the language and signing out.

## Notes

A full height column from 1100 px, a rail of 96 px from 768 px, and under 768 px a top bar with a dock fixed at the bottom. The caller lays the page beside the column (under the bar on a phone) and keeps 132 px free under its content on a phone. No ancestor may have a `transform`, `filter` or `backdrop-filter`, which would hold the dock inside it. The groups of the back-office are not built.
