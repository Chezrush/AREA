# PasswordStrength

How strong a new password is, in four segments and in words.

## Usage

```tsx
<PasswordStrength label="Password strength" score={3} message="Strong." />
```

## Props

- `label`, `score` (0 to 4), `message`.

## Notes

The score is advice: the server decides which password it accepts.
