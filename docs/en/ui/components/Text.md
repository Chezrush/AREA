# Text

Running text in one of the styles of the design.

## Usage

```tsx
<Text tone="muted">{t('areas.hint')}</Text>
```

## Props

- `children, as`: Content; `p` (default), `span` or `div`.
- `variant`: `body` (default), `strong`, `label`, `caption`.
- `tone`: `default`, `muted`, `danger`, `success`, `warning`.
- `icon`: A decorative icon before a footnote.

## Do

Say the state in words, the tone only helps.

## Avoid

A tone as the only sign of a state.

## Difference from the handover

Not in the handover inventory: added to give the text styles one entry point.
