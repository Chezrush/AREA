# ServerSummary (mobile)

What was found at a server address.

## Usage

```tsx
<ServerSummary title={t('server.found', { count })} services={services} />
```

## Props

- `title`.
- `services`: `{ mark, name, color }`.

## On mobile

The drops are decorative; the names are written under them. The rest of the screen is a `HeroPanel`, a `StatusBadge` and a `TextField`.

Each service also takes `provider`, for its official logo.
