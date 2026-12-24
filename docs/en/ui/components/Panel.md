# Panel

A part of a page under its own title.

## Usage

```tsx
<Panel title={t('identity')}>{content}</Panel>
```

## Props

- `title`, `level` (2 by default, or 3).
- `size`: `poster` is the roomier panel of the application (profile, settings, members), with a larger title; `default` is the back-office one.
- `isBare`: no surface, for a titled part whose content brings its own, such as a `DataTable`.
- `actions`: controls at the end of the title line.
- `tone`: `danger` draws a red outline, such as around an incident; `grenadine` fills the panel with
  that syrup, such as around a service that must be linked again.
- `eyebrow`: a line above the title, such as badges and a date.
- `leading`: before the title and the content, such as a `ServiceDrop`; the actions then end the row.
- `href`: the whole panel is one link; it then holds no other control.
- `subtitle`: a line under the title. With `leading`, the content then takes the whole width under that heading.

## Notes

A region named by its title. Use `Card` for a surface without a title.
