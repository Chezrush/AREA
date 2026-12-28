# ToolButton

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ToolButton.md).

Une commande discrète pour les barres d'outils et les lignes, souvent une icône seule. Elle couvre le besoin « IconButton ».

## Utilisation

```tsx
<ToolButton icon={Trash2} aria-label={t('areas.delete')} onPress={remove} />
```

## Props

- `icon` : Une icône Lucide.
- `label` ou `aria-label` : Un seul des deux : texte visible, ou nom de l'icône.
- `context` : lu après le `label` sans être affiché, pour distinguer des lignes semblables.
- `onPress, isDisabled` : Action et état.
- `href, isNewTab` : un lien au lieu d’un bouton, comme pour ouvrir la fiche d’une ligne. Avec `isNewTab`, le dire dans le nom.
- `id` : Par exemple pour placer le focus sur la commande.

## À faire

Mettre un `label` quand la place le permet.

## À éviter

Une icône dont le sens n'est pas évident sans texte.
