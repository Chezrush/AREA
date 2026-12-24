# ProviderLogo

The official logo of a provider on a light disc, so that it reads in both themes.

## Usage

```tsx
<ProviderLogo provider="github" label="GitHub" />
```

## Props

- `provider`: `google`, `discord`, `spotify`, `github`, `twitch`, `microsoft` or `gmail`.
- `size`: `sm`, `md` (default), `lg`.
- `label`: names the provider when no text beside the logo does; without it the logo is decorative.

## Notes

The files and their sources are in `packages/ui-tokens/logos/`. Never recolour or redraw a logo.
