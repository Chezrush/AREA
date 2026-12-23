# FlowChain

The services of an AREA in order.

## Usage

```tsx
<FlowChain steps={steps} summary={t('flow.summary')} activeIndex={running} />
```

## Props

- `steps`: `{ id, mark, color? }`.
- `summary`: The chain in words.
- `activeIndex`: Step running now.

## Notes

The falling and dripping animations of the handover are not built.
