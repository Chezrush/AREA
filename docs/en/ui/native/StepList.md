# StepList (mobile)

The numbered steps of a chain, to read: under the detail of an AREA, or while a run goes.

## Usage

```tsx
<StepList label={t('chain.steps')} steps={[{ id: '1', title: 'A release is published', subtitle: 'GitHub' }]} />
```

## Props

- `label`: names the list.
- `steps`: `id`, `title`, `subtitle`, `mark`, `status`, `isAhead` (not started: written quieter), `note`, `onPress`.

## On mobile

Each step is read as one element. A state always comes with its word in `status`.
