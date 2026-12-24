# ServiceRow (mobile)

One service, to choose or to manage.

## Usage

```tsx
<ServiceRow mark={<ServiceDrop mark="Gh" />} name="GitHub" detail={account} onPress={open} />
```

## Props

- `mark`, `name`, `detail`, `trailing`, `onPress`, `isDisabled`: as on the web.

## On mobile

Rows are 64 dp on Android, 60 pt on iOS. A control in `trailing` is focused apart from the row. Web counterpart: [`ServiceRow`](../components/ServiceRow.md).
