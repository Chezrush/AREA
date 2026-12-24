# KeyValue (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/KeyValue.md).

Des faits sur une chose, chacun avec son nom.

## Utilisation

```tsx
<KeyValue layout="stacked" rows={[{ label: t('mail.to'), value: address }]} />
```

## Props

- `rows` : `{ label, value }`.
- `layout` : `columns` (défaut) ou `stacked`.

## Sur mobile

Chaque nom est lu avec sa valeur. Équivalent web : [`KeyValue`](../components/KeyValue.md).
