# OgCard

> Traduction. La référence est la [page anglaise](../../../en/ui/components/OgCard.md).

L’image 1200 × 630 qui accompagne un lien partagé.

## Utilisation

```tsx
<OgCard tone="mandarine" kindLabel="Shared AREA" title="Live Twitch" chain={drops} width={560} />
```

## Props

- `tone`, `kindLabel`, `title`, `description`.
- `pills`, `isLocked`, `portrait`, `subline`.
- `chain`, `isChainAbove`, `moreSteps`, `scatter`.
- `owner`, `members`, `moreMembers`, `stats`, `list`, `footnote`.
- `width` : réduit l’aperçu.

## Notes

Ses couleurs ne suivent pas le thème. C’est une seule image pour les technologies d’assistance. Un contenu privé ne lui passe aucun nom.

`separator` (« : » par défaut) est la ponctuation entre le type et le titre dans l’alternative textuelle ; elle vient des traductions.

Chaque service accepte aussi `provider`, qui dessine son logo officiel à la place des lettres.
