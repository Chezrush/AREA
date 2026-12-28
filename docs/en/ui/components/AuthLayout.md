# AuthLayout

The pages of a person who is not signed in, and `AuthSeparator`.

## Usage

```tsx
<AuthLayout logo={<Logo />} title="Sign in" cardLabel="Sign in">…</AuthLayout>
```

## Props

- `logo`, `cardLabel`, `children`: Always.
- `title`, `tagline`, `illustration`, `toolbar`: The poster side.
- `isTitleLarge`: a one-word title drawn bigger, as on the sign-in page.
- `motion`: `isPaused`, `pauseLabel`, `playLabel`, `onToggle`. A round button before the tagline pauses the moving illustration (WCAG 2.2.2).
- `isCentered`: The logo and the card alone.
- `admin` (with `isCentered`): the signed-out pages of the back-office. `brandTag`, `environment`, `title`, `intro?`, `back?` and `footer?`: a 460 px card, the colour bar of the environment and its badge.
- `AuthSeparator`: `label`, a line with words.
- `mainId`: Id of the main part, where a "skip to content" link leads.

## Notes

It renders the `main` landmark: use it as the whole page.
