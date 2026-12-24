# ProviderButton

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ProviderButton.md).

Se connecte avec un fournisseur d’identité.

## Utilisation

```tsx
<ProviderButton mark="Go" label="Continue with Google" onPress={signIn} />
```

## Props

- `mark`, `label`.
- `onPress` ou `href`.

## Notes

La marque est décorative.

Chaque service accepte aussi `provider`, qui dessine son logo officiel à la place des lettres.
