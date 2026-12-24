# SideNav

> Traduction. La référence est la [page anglaise](../../../en/ui/components/SideNav.md).

La navigation principale de l’application web.

## Utilisation

```tsx
<SideNav label={t('nav')} header={<Logo />} items={items} current="areas" />
```

## Props

- `label` : Nomme la zone.
- `items` : `{ id, label, icon, href, count? }`.
- `current` : Page affichée (`aria-current`).
- `header` : Au-dessus des liens.

## Notes

Complète à partir de 1100 px, rail d’icônes à partir de 768 px, rangée sous 768 px ; l’appelant place cette rangée en bas. Les groupes du back-office ne sont pas écrits.
