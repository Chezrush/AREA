# FlowChain (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/FlowChain.md).

Les services d’un AREA dans l’ordre, en gouttes d’un même liquide, dessinées avec `react-native-svg` à partir de `@area/ui-tokens/liquid`.

## Utilisation

```tsx
<FlowChain steps={steps} summary={t('chain.summary')} activeIndex={3} />
```

## Props

- `steps` (`id`, `mark`), `summary` : la chaîne en mots.
- `activeIndex`, `reached`, `isOff`, `isDisconnected`, `isConnecting`, `tone` : comme sur le web.
- `isRippling` : une vague parcourt une chaîne pleine, pour une exécution réussie.
- `size` : `xs` (dans une ligne d’équipe), `sm`, `md` (dans un bloc, par défaut), `lg` (exécution terminée), `xl` (exécution suivie en direct), `card` (la paire d’une carte du store).

## Sur mobile

C’est une seule image nommée par `summary`. Elle rétrécit à la largeur de l’écran. Une étape en cours bouge ; avec les animations réduites la chaîne est dessinée immobile. Équivalent web : [`FlowChain`](../components/FlowChain.md).

Chaque étape accepte aussi `provider`, qui dessine son logo officiel à la place des lettres.
