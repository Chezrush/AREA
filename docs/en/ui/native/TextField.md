# TextField (mobile)

A labelled text input, of one line or several.

## Usage

```tsx
<TextField label={t('login.email')} type="email" autoComplete="email" value={email} onChange={setEmail} />
```

## Props

- `label`, `hint`, `error`.
- `value`, `defaultValue`, `onChange`, `onBlur`.
- `onSubmit`: the return key of the keyboard, whose word is `returnKey` (`done`, `go`, `next`, `search`, `send`).
- `type`: `text`, `email`, `password`, `url`, `tel`, `number`.
- `autoCapitalize` (`none`, `characters`): for a value that is not a sentence, such as a code; the keyboard does not correct it.
- `autoFocus`: takes the focus when it appears, for the only field of a step.
- `autoComplete`, `placeholder`, `isRequired` with `requiredLabel` (such as "required", written and read after the label), `isDisabled`, `isReadOnly`, `isMultiline`.
- `icon`, `action`, `labelAction`.

## On mobile

No `name`. `autoComplete` takes React Native values (`current-password`, `new-password`...). The error, or else the hint, is the accessibility hint; the error is announced. Web counterpart: [`TextField`](../components/TextField.md).
