# HeroCallout

> Traduction. La référence est la [page anglaise](../../../en/ui/components/HeroCallout.md).

La chose à traiter en premier, dans un bloc de sirop.

## Utilisation

```tsx
<HeroCallout value="27" title={title} detail={detail}
  action={<Button variant="ink" size="sm" label={t('handle')} />} />
```

## Props

- `value, title, detail`.
- `action` : un Button « ink ».
- `tone` : grenadine par défaut.

## Notes

Le nombre est lu avec le titre. Un seul par page.
