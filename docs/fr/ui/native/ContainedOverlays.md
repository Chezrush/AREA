# ContainedOverlays (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/ContainedOverlays.md).

Garde les `Dialog`, `Sheet` et `ActionSheet` de ses enfants à l’intérieur de la vue qui les entoure.

## Utilisation

```tsx
<View style={{ overflow: 'hidden' }}>
  <ContainedOverlays>{screen}</ContainedOverlays>
</View>
```

## Props

- `children`.

## Sur mobile

Sert aux aperçus, comme le téléphone des écrans Storybook : sans lui un calque couvre toute la fenêtre. Il ne piège pas le focus et ne gère pas le bouton retour, donc l’application ne l’utilise pas. `Menu` et `Select` ne sont pas concernés. Pas d’équivalent web.
