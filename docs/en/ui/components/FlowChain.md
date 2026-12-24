# FlowChain

The services of an AREA in order, as drops of one liquid. A passed step melts into the next one, the running step has a pistachio core pushing forward, pending steps are separate discs.

## Usage

```tsx
<FlowChain steps={steps} summary={t('flow.summary')} activeIndex={running} />
<FlowChain size="sm" steps={steps} summary={t('flow.summary')} />
```

## Props

- `steps`: `{ id, mark, name? }`; `name` is written under the mark at size `xl`. `color` is deprecated and not drawn: the chain is one liquid.
- `summary`: The chain in words. It is all that assistive technologies read.
- `activeIndex`: Step running now.
- `reached`: Last step the liquid reaches. Defaults to `activeIndex`, else to the last step.
- `isOff`: Paused: the liquid drains.
- `isDisconnected`: With two steps only, the drops are apart and reach for each other. `false` joins them again.
- `isConnecting`: With `isDisconnected`, the drops try harder.
- `size`: `lg` (default) in a block, `sm` in a row of a list, `xl` for a poster such as a sign in page.
- `tone`: Syrup of the liquid. Orgeat without it.

## Notes

The paths are rendered in their final state. `requestAnimationFrame` runs while a step runs or a broken pair is connecting, and for the short time a change takes to pour. Nothing moves when the system asks for reduced motion. The chain shrinks when its place is narrower than it.

`AreaCard` sets the colours of the pending discs with `--creux`, `--creux-off` and `--creux-ink`.

Each service also takes `provider`, which draws its official logo instead of the letters. On size `xl`, the logo of a named service is smaller and higher, over its name.
