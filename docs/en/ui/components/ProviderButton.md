# ProviderButton

Signs in with an identity provider.

## Usage

```tsx
<ProviderButton mark="Go" label="Continue with Google" onPress={signIn} />
```

## Props

- `mark`, `label`.
- `onPress` or `href`.

## Notes

The mark is decorative.

Each service also takes `provider`, which draws its official logo instead of the letters.
