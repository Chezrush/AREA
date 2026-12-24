# ImpersonationBar

> Traduction. La référence est la [page anglaise](../../../en/ui/components/ImpersonationBar.md).

Garde visible qu’un membre de l’équipe est dans le compte d’une autre personne.

## Utilisation

```tsx
<ImpersonationBar title={title} detail={detail} timeLeft="24:12" timeLabel={t('timeLeft')}
  endLabel={t('end')} onEnd={end}>
  {app}
</ImpersonationBar>
```

## Props

- `title, detail` : quel compte, ce qui est permis et pourquoi.
- `timeLeft, timeLabel` : le temps restant, et ce qu’il désigne.
- `endLabel, onEnd` : met fin à l’accès.
- `children` : le compte consulté.

## Notes

La barre reste en haut et un cadre entoure la fenêtre. L’appelant décompte le temps.
