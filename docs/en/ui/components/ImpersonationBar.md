# ImpersonationBar

Keeps in sight that a team member is inside someone else’s account.

## Usage

```tsx
<ImpersonationBar title={title} detail={detail} timeLeft="24:12" timeLabel={t('timeLeft')}
  endLabel={t('end')} onEnd={end}>
  {app}
</ImpersonationBar>
```

## Props

- `title, detail`: whose account, what may be done and why.
- `timeLeft, timeLabel`: the time before the end, and what it is.
- `endLabel, onEnd`: ends the access.
- `children`: the account being looked at.

## Notes

The bar stays at the top and a frame surrounds the window. The caller counts the time down.
