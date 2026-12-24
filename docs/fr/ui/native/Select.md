# Select (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Select.md).

Un choix unique dans une liste qui s'ouvre.

## Utilisation

```tsx
<Select label={t('settings.theme')} placeholder={t('common.choose')} options={themes} value={theme} onChange={setTheme} />
```

## Props

- `label`, `hint`, `error`, `options`, `placeholder`, `icon`.
- `value`, `defaultValue`, `onChange`, `isDisabled`.
- `cancelLabel` : ajoute un bouton qui ferme la liste.

## Sur mobile

La liste est une feuille en bas sur iOS et une boîte de dialogue sur Android ; Retour et le geste d'échappement d'iOS la ferment. Pas de `name` ni de `isRequired`. Équivalent web : [`Select`](../components/Select.md).
