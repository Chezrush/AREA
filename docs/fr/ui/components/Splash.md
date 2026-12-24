# Splash

> Traduction. La référence est la [page anglaise](../../../en/ui/components/Splash.md).

L’écran du lancement et du premier chargement.

## Utilisation

```tsx
<Splash label="AREA, loading" onDone={showApp} />
```

## Props

- `label` : annoncé.
- `onDone` : joue le lancement jusqu’au bout, puis est appelé.

## Notes

Le lancement finit par deux vagues de couleur, puis une de la couleur de la page : le premier écran s’enchaîne sans coupure. Si le mouvement est réduit, le logo est fixe et `onDone` arrive après 1,2 s.
