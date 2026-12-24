# DividedList

Lines told apart by a hairline, inside a surface: progress of a task, failures and their counts,
devices, latest runs.

## Usage

```tsx
<Panel title={t('progress')}>
  <DividedList>
    <DividedRow leading={drop} title="AREA" subtitle={t('areas')} trailing={badge} />
  </DividedList>
</Panel>
```

## Props

- `DividedList`: `label` when no title around it names the list, and its rows.
- `DividedRow`: `title`, `subtitle`, `leading`, `trailing`, and `children` under the text.
- `isProse`: the title is running text, such as a note, and the subtitle says who wrote it.
- `isWrapping`: for several controls in `trailing`; they go under the text when the row is too narrow.

## Notes

It draws no surface: put it in a `Panel` or a `Card`. For rows that are a surface of their own or lead
somewhere, use `List` and `ListRow`.
