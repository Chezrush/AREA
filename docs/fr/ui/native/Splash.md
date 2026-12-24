# Splash (mobile)

> Traduction. La référence est la [page anglaise](../../../en/ui/native/Splash.md).

L’ouverture de l’application : une goutte tombe et écrit AREA. 2,8 s au premier lancement ; ensuite seul le premier A bascule, 0,9 s.

## Utilisation

```tsx
<Splash label="AREA" isShort={hasOpenedBefore} onDone={showApp} />
```

## Props

- `label` : le nom lu par les lecteurs d’écran.
- `isShort` : lancements suivants.
- `onDone` : afficher l’application.

## Sur mobile

Il remplit son parent. Avec les animations réduites le mot est déjà écrit et `onDone` arrive après 1,2 s. L’écran de lancement natif du système (avant le JavaScript) se configure dans l’application, pas ici.
