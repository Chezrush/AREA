# FlowChain (mobile)

The services of an AREA in order, as drops of one liquid, drawn with `react-native-svg` from `@area/ui-tokens/liquid`.

## Usage

```tsx
<FlowChain steps={steps} summary={t('chain.summary')} activeIndex={3} />
```

## Props

- `steps` (`id`, `mark`), `summary`: the chain in words.
- `activeIndex`, `reached`, `isOff`, `isDisconnected`, `isConnecting`, `tone`: as on the web.
- `isRippling`: a wave runs through a full chain, for a run that went well.
- `size`: `xs` (in a row of a team), `sm`, `md` (in a block, the default), `lg` (finished run), `xl` (run followed live), `card` (the pair of a card of the store).

## On mobile

It is one image named by `summary`. It shrinks to the width of the screen. A running step moves; with reduced motion the chain is drawn still. Web counterpart: [`FlowChain`](../components/FlowChain.md).

Each step also takes `provider`, which draws its official logo instead of the letters.
