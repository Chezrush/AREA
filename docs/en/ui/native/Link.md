# Link (mobile)

A navigation that stands on its own, such as in a list or under a form.

## Usage

```tsx
<Link href={termsUrl} external newTabLabel={t('common.opensBrowser')}>{t('legal.terms')}</Link>
```

## Props

- `href`, `children`, `icon`.
- `onPress`: takes the press instead of opening `href`.
- `external`, `newTabLabel`: shows the arrow and reads the label.
- `isInline`: inside a `Text`, takes the size of the sentence, without icon.

## On mobile

`onPress` is added for screens of the app. `newTabLabel` is read as the hint. Web counterpart: [`Link`](../components/Link.md).
