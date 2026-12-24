# CommandPalette

Search for anything of the back-office and go to it, with the keyboard alone.

## Usage

```tsx
<CommandPalette isOpen={isOpen} onOpenChange={setOpen} label={t('palette')} query={query}
  onQueryChange={setQuery} groups={groups} onSelect={go} emptyLabel={t('nothing')} closeKey="Esc" closeLabel={t('close')} />
```

## Props

- `isOpen, onOpenChange`, `label`.
- `query, onQueryChange`, `groups`: already filtered by the caller.
- `onSelect(id)`, `emptyLabel`, `emptyDetail?` (what the search covers, under the label), `closeKey`, `closeLabel` (the close button of a small screen), `footer?`.

## Notes

The focus stays in the field; arrows choose, Enter opens, Escape closes.

Escape closes at once, even with a query.
