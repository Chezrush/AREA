# BuilderStep (mobile)

A trigger, condition or reaction, to read.

## Usage

```tsx
<BuilderStep mark={<ServiceDrop mark="Gm" size="lg" />} title={step.title} subtitle={step.service} />
```

## Props

- `mark`, `title`, `subtitle`, `status`, `error`, `isLive`, `isTrigger`, `onPress`: as on the web.

## On mobile

Read only: no `tools`, `isSelected`, `isNew` nor `EmptyStep`, since a mobile app does not build workflows. The status is written under the subtitle. Web counterpart: [`BuilderStep`](../components/BuilderStep.md).
