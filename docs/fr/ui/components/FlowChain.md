# FlowChain

> Traduction. La référence est la [page anglaise](../../../en/ui/components/FlowChain.md).

Les services d’un AREA dans l’ordre, comme des gouttes d’un même liquide. Une étape passée se fond dans la suivante, l’étape en cours a un noyau pistache qui pousse vers la suite, les étapes en attente sont des disques séparés.

## Utilisation

```tsx
<FlowChain steps={steps} summary={t('flow.summary')} activeIndex={running} />
<FlowChain size="sm" steps={steps} summary={t('flow.summary')} />
```

## Props

- `steps` : `{ id, mark, name? }` ; `name` est écrit sous la marque en taille `xl`. `color` est déprécié et n’est pas dessiné : la chaîne est un seul liquide.
- `summary` : La chaîne en mots. C’est tout ce que lisent les technologies d’assistance.
- `activeIndex` : Étape en cours.
- `reached` : Dernière étape atteinte par le liquide. Par défaut `activeIndex`, sinon la dernière étape.
- `isOff` : En pause : le liquide se retire.
- `isDisconnected` : Avec deux étapes seulement, les gouttes sont séparées et se cherchent. `false` les réunit.
- `isConnecting` : Avec `isDisconnected`, les gouttes essaient plus fort.
- `size` : `lg` (par défaut) dans un bloc, `sm` dans une ligne de liste, `xl` pour une affiche comme la page de connexion.
- `tone` : Sirop du liquide. Orgeat sans cette prop.

## Notes

Les tracés sont rendus dans leur état final. `requestAnimationFrame` tourne pendant qu’une étape est en cours ou qu’une paire rompue se reconnecte, et le court instant où un changement se verse. Rien ne bouge quand le système demande de réduire les animations. La chaîne rétrécit quand sa place est plus étroite qu’elle.

`AreaCard` règle les couleurs des disques en attente avec `--creux`, `--creux-off` et `--creux-ink`.

Chaque service accepte aussi `provider`, qui dessine son logo officiel à la place des lettres. En taille `xl`, le logo d’un service nommé est plus petit et plus haut, au-dessus de son nom.
