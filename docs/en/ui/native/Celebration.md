# Celebration (mobile)

The end of a run that went well: pistache pours over the screen and drops burst out.

## Usage

```tsx
<Celebration title={t('run.done')} description={summary} chain={<FlowChain size="lg" … />} actions={buttons} />
```

## Props

- `title`: one short word. `description`.
- `close`, `status` (StatusBadge of kind `ink`), `chain`, `actions`.
- `topInset`, `bottomInset`.

## On mobile

Show it over the screen of the run. The title rises letter by letter and is a header announced on Android as it appears. Pass `isRippling` to the chain. The content scrolls when it does not fit. With reduced motion everything is in place at once.
