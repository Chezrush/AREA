# StepConnector (mobile)

The liquid neck that joins two steps. Put it right between them, without any gap.

## Usage

```tsx
<StepConnector isDone />
<StepConnector branch={t('condition.otherwise')} endLabel={t('chain.end')} />
```

## Props

- `branch`, `endLabel`, `isLive`, `isDone`, `isFromTrigger`: as on the web.

## On mobile

There is no `onInsert`: the builder exists only on the web. The relay dot of a live neck does not move when motion is reduced. Web counterpart: [`StepConnector`](../components/StepConnector.md).

When its step is reached, the colour runs down it in 900 ms.
