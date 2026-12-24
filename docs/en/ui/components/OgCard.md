# OgCard

The 1200 × 630 image that goes with a shared link.

## Usage

```tsx
<OgCard tone="mandarine" kindLabel="Shared AREA" title="Live Twitch" chain={drops} width={560} />
```

## Props

- `tone`, `kindLabel`, `title`, `description`.
- `pills`, `isLocked`, `portrait`, `subline`.
- `chain`, `isChainAbove`, `moreSteps`, `scatter`.
- `owner`, `members`, `moreMembers`, `stats`, `list`, `footnote`.
- `width`: Scales the preview.

## Notes

Its colours do not follow the theme. It is one image for assistive technologies. A private content passes no name to it.

`separator` (":" by default) is the punctuation between the kind and the title in the text alternative; set it from the translations.

Each service also takes `provider`, which draws its official logo instead of the letters.
