# LiveActivity (mobile)

The look of a run followed outside the app. **These are not Live Activities**: the real ones need platform code (ActivityKit and SwiftUI on iOS, a notification with a progress style on Android). Use them as the reference of that code and as previews in the app.

## Usage

```tsx
<LiveActivity appName="AREA" state={stepLabel} title={area.name} progress={{ current: 3, total: 4, label: stepLabel }} />
```

## Props

- `LiveActivity`: the iOS lock screen card, for a running step or a pending review.
- `DynamicIsland`: `form` `compact`, `minimal` or `expanded`.
- `LiveUpdate`: the Android notification with a segment per step, two actions at most.
- `ProgressSteps`: dots and lines of the iOS surfaces.
- `outcome` (`succeeded`, `failed`) on the card and the island: the run is over, in pistache or grenadine. Say it in the words too.
- `StatusBarChip`: the Android status bar chip, seven characters at most.
- `LiveActivity` also takes `attempts` (one segment per try), `countdown` (value and caption beside the title), and `onPress` with `openLabel` to open the run. `DynamicIsland` takes `attempts` when expanded.
- `LiveUpdate`: `progress` is optional; `bar` is `segments`, `continuous` or `classic`; `isExpanded`, `onToggle` and `toggleLabel` fold its actions.

## On mobile

They never carry the content of a message.
