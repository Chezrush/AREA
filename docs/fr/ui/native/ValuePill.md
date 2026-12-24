# ValuePill (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ValuePill.md).

Une valeur prise à une étape précédente, montrée par son nom.

## Utilisation

```tsx
<ValuePill label={t('value.subject')} />
```

## Props

- `label`, `mark`, `size` (`inline`, `pick`), `onPress`, `error`, `errorLabel` : comme sur le web.

## Sur mobile

Une valeur manquante est lue avec `errorLabel` et porte une icône. La cible tactile d’une petite pastille est plus grande qu’elle n’en a l’air. Équivalent web : [`ValuePill`](../components/ValuePill.md).
