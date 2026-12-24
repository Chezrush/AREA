# ServiceRow

One service, to choose or to manage.

## Usage

```tsx
<ServiceRow mark={drop} name={service.name} onPress={choose} />
```

## Props

- `mark, name, detail`: Content.
- `trailing`: Badge or button; a button keeps its own press.
- `onPress, isDisabled`: Makes the whole row a choice, with a chevron.
- `href`: The row is a link. `isOutlined`: A rounded outline around the row.

## Notes

The catalogue comes from the server: never write it in the client.
