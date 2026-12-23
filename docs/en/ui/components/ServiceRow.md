# ServiceRow

One service, to choose or to manage.

## Usage

```tsx
<ServiceRow mark={drop} name={service.name} onPress={choose} />
```

## Props

- `mark, name, detail`: Content.
- `trailing`: Badge or button, outside the choice.
- `onPress, isDisabled`: Makes the row a choice.

## Notes

The catalogue comes from the server: never write it in the client.
