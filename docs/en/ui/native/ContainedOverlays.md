# ContainedOverlays (mobile)

Keeps the `Dialog`, `Sheet` and `ActionSheet` of its children inside the view around them.

## Usage

```tsx
<View style={{ overflow: 'hidden' }}>
  <ContainedOverlays>{screen}</ContainedOverlays>
</View>
```

## Props

- `children`.

## On mobile

It is for previews, such as the phone of the Storybook screens: without it an overlay covers the whole window. It gives no focus trap and does not handle the back button, so the application does not use it. `Menu` and `Select` are not concerned. No web counterpart.
