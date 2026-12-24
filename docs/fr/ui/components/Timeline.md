# Timeline

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Timeline.md).

Ce qui s’est passé, du plus récent au plus ancien.

## Utilisation

```tsx
<Timeline days={[{ id: 'today', label: t('today'), events }]} />
```

## Props

- `days` : `{ id, label?, events }` ; un événement est `{ id, time, title, text?, author?, icon?, tone? }`.
- `variant` : `thread` (défaut, pastilles) ou `log` (l’heure d’abord).

## Notes

Les étapes d’une exécution relèvent de `RunTimeline`.
