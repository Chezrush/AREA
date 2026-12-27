# AreaCard

One AREA of a list, as a large block of its syrup with drips under it. `AreaStack` piles the blocks up.

## Usage

```tsx
<AreaStack label={t('areas.all')}>
  {areas.map((area) => (
    <AreaCard key={area.id} name={area.name} href={`/areas/${area.id}`} chain={<FlowChain … />} />
  ))}
</AreaStack>
```

## Props

- `name, href`: Title and its link.
- `chain`: A FlowChain.
- `status, meta`: StatusBadge and last run.
- `actions`: Switch or Menu.
- `tone`: Syrup of the AREA. Mandarine by default.
- `isPaused`: The block dries up; add a status in words too.
- `needsAction`: The block turns grenadine, even when paused.
- `description, services`: What the AREA does, and its services in words.
- `notice, callToAction`: Why it needs an action, and the button that does it.
- `level`: Level of the title, 3 by default. `linkId`: Id of its link, such as to move the focus there.

`AreaStack` takes `label`, which names the list, and keyed `AreaCard` elements as children.

## Notes

The title is an `h3`: use it under an `h2`. The columns follow the width of the block, not of the window. The drips are decorative, and the last block of a stack has none.
