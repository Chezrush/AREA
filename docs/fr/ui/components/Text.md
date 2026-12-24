# Text

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Text.md).

Du texte courant dans un des styles du design.

## Utilisation

```tsx
<Text tone="muted">{t('areas.hint')}</Text>
```

## Props

- `children, as` : Contenu ; `p` (défaut), `span` ou `div`.
- `variant` : `body` (défaut), `strong`, `label`, `caption`.
- `tone` : `default`, `muted`, `danger`, `success`, `warning`.
- `icon` : Une icône décorative devant une note.

## À faire

Dire l'état avec des mots, le ton ne fait qu'aider.

## À éviter

Un ton comme seul signe d'un état.

## Écart avec la Passation

Absent de l'inventaire de la Passation : ajouté pour donner un seul point d'entrée aux styles de texte.
