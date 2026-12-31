# TextField (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/TextField.md).

Un champ de saisie avec libellé, d'une ou plusieurs lignes.

## Utilisation

```tsx
<TextField label={t('login.email')} type="email" autoComplete="email" value={email} onChange={setEmail} />
```

## Props

- `label`, `hint`, `error`.
- `value`, `defaultValue`, `onChange`, `onBlur`.
- `onSubmit` : la touche retour du clavier, dont `returnKey` choisit le mot (`done`, `go`, `next`, `search`, `send`).
- `type` : `text`, `email`, `password`, `url`, `tel`, `number`.
- `autoCapitalize` (`none`, `characters`) : pour une valeur qui n'est pas une phrase, comme un code ; le clavier ne la corrige pas.
- `autoFocus` : prend le focus à son apparition, pour le seul champ d'une étape.
- `autoComplete`, `placeholder`, `isRequired` avec `requiredLabel` (par exemple « obligatoire », écrit et lu après le libellé), `isDisabled`, `isReadOnly`, `isMultiline`.
- `icon`, `action`, `labelAction`.

## Sur mobile

Pas de `name`. `autoComplete` prend les valeurs de React Native (`current-password`, `new-password`...). L'erreur, sinon l'aide, sert d'indice d'accessibilité ; l'erreur est annoncée. Équivalent web : [`TextField`](../components/TextField.md).
