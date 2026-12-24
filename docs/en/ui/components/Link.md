# Link

A navigation that stands on its own, such as in a list or under a form. It is a box of at least 44 px, so it does not wrap inside a sentence.

## Usage

```tsx
<Link href="/services">{t('nav.services')}</Link>
```

## Props

- `href, children`: Address and content.
- `icon`: before the text, such as an arrow for a way back.
- `external, newTabLabel`: Opens a new tab; the label says so and is required then.
- `isInline`: A link inside a sentence, which keeps the height of the line.

## Do

A text that says where the link goes.

## Avoid

"Click here"; a link to run an action (use `Button`).

## Difference from the handover

The handover lists a visited state but draws none: there is no visited style.
