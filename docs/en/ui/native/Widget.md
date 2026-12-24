# Widget (mobile)

The look of the home screen widgets. **These are not widgets**: a real one needs platform code (WidgetKit in SwiftUI on iOS, Glance or RemoteViews on Android) and cannot run React Native components. Use them as the reference of that code and as previews in the app.

## Usage

```tsx
<SwitchWidget size="small" name={area.name} isOn stateLabel={t('area.active')} toggleLabel={t('area.toggle')} />
```

## Props

- All: `size` (`small`, `medium`, `large`), `onPress`.
- `SwitchWidget`: one AREA and its switch; the large format lists its `runs`. `RunsWidget`: latest runs (1, 3 or 7 by size). `staleLabel` says that data is old.
- `SummaryWidget`: failures, successes, active AREAs; the large format adds `runs` under `runsLabel`. `staleLabel` says that data is old.
- `ReconnectWidget`: a service that lost its access; the large format lists `points` (icon and sentence), `staleLabel` says that data is old.
- `MessageWidget`: empty or signed out. `icon` sits in a disc, `isResolved` writes the title as good news, `isPoster` writes it as a poster, `isSignedOut` puts the large disc above the eyebrow and its icon.
- `LockWidget`: the iOS lock screen, `shape` `circular`, `rectangular` or `inline`, read in one sentence by `label`; a circular one can go without `icon`.

## On mobile

With `onPress`, a touch anywhere opens the widget; screen readers find one button that says everything written, beside the controls.

Sizes follow the boards of each platform. `WidgetAppearance colours="tinted"` (iOS) or `"dynamic"` (Android) previews the colours the system gives the widgets inside; the dynamic ones are a sample of one green wallpaper. A `rectangular` `LockWidget` can also go without `icon`.
