# BuilderStep (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/BuilderStep.md).

Un déclencheur, une condition ou une réaction, en lecture.

## Utilisation

```tsx
<BuilderStep mark={<ServiceDrop mark="Gm" size="lg" />} title={step.title} subtitle={step.service} />
```

## Props

- `mark`, `title`, `subtitle`, `status`, `error`, `isLive`, `isTrigger`, `onPress` : comme sur le web.

## Sur mobile

En lecture seule : ni `tools`, ni `isSelected`, `isNew` ou `EmptyStep`, car l’application mobile ne construit pas de workflows. L’état est écrit sous le sous-titre. Équivalent web : [`BuilderStep`](../components/BuilderStep.md).
