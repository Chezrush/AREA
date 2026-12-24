# StatusBadge (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/StatusBadge.md).

L'état d'un AREA, d'une exécution ou d'une connexion.

## Utilisation

```tsx
<StatusBadge {...runStatus.failed} label={t('run.failed')} />
```

## Props

- `kind` : `ok`, `neutral`, `live`, `warn`, `bad`, `ink`.
- `icon`, `label` : un état n'est jamais une couleur seule. Le chargement tourne.
- `runStatus` : le type et l'icône de chaque état d'une exécution.
- `isBare` l’écrit sans pastille, par exemple au bout d’une ligne.

## Sur mobile

Suit les pastilles des planches : `ok` et `neutral` discrets, `live` pistache, `warn` orgeat contourée, `bad` grenadine. Le badge web utilise des teintes douces. Dans un bloc d'AREA (`AreaBlockContext`), un état calme est nu, `live` reste pistache et les autres sont cassis. Un nouvel essai prévu est discret, comme sur les planches. `LiveRun` et `RunTimeline` écrivent `ok` et `neutral` nus, `RunList` écrit `ok` nu. Équivalent web : [`StatusBadge`](../components/StatusBadge.md).
