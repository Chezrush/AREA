# ServiceRow (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ServiceRow.md).

Un service, à choisir ou à gérer.

## Utilisation

```tsx
<ServiceRow mark={<ServiceDrop mark="Gh" />} name="GitHub" detail={account} onPress={open} />
```

## Props

- `mark`, `name`, `detail`, `trailing`, `onPress`, `isDisabled` : comme sur le web.

## Sur mobile

Les lignes font 64 dp sur Android, 60 pt sur iOS. Un contrôle dans `trailing` prend le focus à part de la ligne. Équivalent web : [`ServiceRow`](../components/ServiceRow.md).
