# NotificationPreview

Une notification push telle que le téléphone l'affichera, avant son envoi.

## Utilisation

```tsx
<NotificationPreview platform="ios" caption={t('preview.ios')} appName="AREA" time={t('now')} title={title} body={body} />
```

## Propriétés

- `platform` : `ios` ou `android`, le système dont l'apparence est imitée.
- `caption` : dit ce qui est montré ; elle nomme la figure.
- `appName, time, title, body` : le contenu de la notification.

## Notes

Les couleurs et les polices sont celles des téléphones : elles ne suivent pas le thème de la page.
L'icône de l'application est décorative. Le texte passe à la ligne au lieu d'être coupé : l'aperçu ne
montre donc pas où un téléphone le tronque.
