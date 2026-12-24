# ServiceState

One service and its state in a small pill, such as each access being revoked during an account
deletion.

## Usage

```tsx
<ServiceState drop={<ServiceDrop mark="Gh" color="cassis" />} name="GitHub" status={badge} />
```

## Props

- `drop`: a `ServiceDrop`, shown small.
- `name`: the name of the service.
- `status`: a `StatusBadge`.

## Notes

The state is written in the badge: it is never told by the colour alone.
