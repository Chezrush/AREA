# StepList (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/StepList.md).

Les étapes numérotées d’une chaîne, en lecture : sous le détail d’un AREA, ou pendant une exécution.

## Utilisation

```tsx
<StepList label={t('chain.steps')} steps={[{ id: '1', title: 'A release is published', subtitle: 'GitHub' }]} />
```

## Props

- `label` : nomme la liste.
- `steps` : `id`, `title`, `subtitle`, `mark`, `status`, `isAhead` (pas commencée : écrite en retrait), `note`, `onPress`.

## Sur mobile

Chaque étape est lue comme un seul élément. Un état vient toujours avec son mot dans `status`.
