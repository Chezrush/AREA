# AreaCard (mobile)

One AREA of a list, as a block of its syrup with drips under it. `AreaStack` piles the blocks up.

## Usage

```tsx
<AreaStack label={t('areas.all')}>
  {areas.map((area) => (
    <AreaCard key={area.id} name={area.name} onPress={() => open(area)} chain={<FlowChain … />} />
  ))}
</AreaStack>
```

## Props

- `name`, `onPress`: the title; pressing it opens the AREA. `onPress` replaces the `href` of the web.
- `chain`: a FlowChain. `status`, `meta`: a StatusBadge and the last run. `actions`: a Switch or a menu button.
- `tone`: syrup of the AREA, mandarine by default. `isPaused`: the block dries up; say it in words too. `needsAction`: the block turns grenadine, even when paused.
- `description`, `services`, `notice`, `callToAction`: as on the web.
- `AreaStack`: `label` names the list, the children are keyed `AreaCard` elements, `isStale` fades what dates from the last connection (say so in a Notice too).

## On mobile

Colour pours from the switch and dries back into it; drips swell slowly; the block gives under a touch. Nothing moves when motion is reduced. The last block of a stack has no drips. Web counterpart: [`AreaCard`](../components/AreaCard.md).

The drips fall once as the block fills.
