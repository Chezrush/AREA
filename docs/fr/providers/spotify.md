> **Traduction** de [`docs/en/providers/spotify.md`](../../en/providers/spotify.md). En cas d'écart, la version anglaise fait foi.

# Spotify

Code : `server/internal/connector/providers/spotify/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `saved_track` | action, interrogée (60 s, 30 s au minimum) | aucun | `track_uri`, `track_name`, `artist_name`, `track_url`, `added_at` |
| `playing_track` | action, interrogée (10 s, 5 s au minimum) | `track` (lien, URI ou identifiant) | `title`, `artists`, `url`, `track_uri` |
| `add_to_playlist` | réaction | `playlist` (lien, URI ou identifiant), `track_uri` (`spotify:track:…`) | `snapshot_id` |

Aucun de ces composants ne demande un compte Premium à l'utilisateur connecté (le propriétaire de
l'application, lui, en a besoin, voir plus bas). Les composants qui pilotent le lecteur, comme l'ajout à
la file d'attente, ont été écartés : Spotify les réserve aux utilisateurs Premium.

## Détection des titres likés

`connector` lit `GET /me/tracks`, cinquante titres par page. Le curseur garde le moment où le titre le
plus récent vu a été enregistré, et les titres qui partagent cette seconde. Le premier passage se
contente de le noter : la bibliothèque existante n'est pas rejouée. Un titre retiré puis enregistré de
nouveau est un nouvel événement.

**Limites :** un passage lit au plus cinq pages, donc au-delà de 250 titres enregistrés entre deux
passages, les plus anciens sont sautés. Un titre retiré pendant la lecture de plusieurs pages peut en
faire manquer un au passage. Le passage compte sur le fait que Spotify liste les plus récents d'abord,
ce que sa référence ne dit pas.

## Détection d'un titre en cours d'écoute

`connector` lit `GET /me/player/currently-playing`, qui répond `204` quand rien ne joue. Un événement
est émis quand le titre est vu en lecture pour la première fois ; aucun tant qu'il reste le titre
courant, donc ni une pause ni sa reprise. Il compte de nouveau une fois qu'un autre titre a été vu, ou
quand il revient au début après que rien n'a joué. Un titre déjà présent au premier passage ne donne
aucun événement : lancer un autre titre, puis celui voulu.

**Limites :**

- `engine` interroge toutes les `ENGINE_POLL_INTERVAL` (1 minute par défaut), pas à l'intervalle
  ci-dessus. Une écoute plus courte peut être manquée : le régler à `10s` pour cette action.
- Un titre écouté en boucle donne un seul événement. Une session privée apparaît comme rien en lecture.
- Après que rien n'a joué, une nouvelle écoute vue pour la première fois plus loin dans le titre que la
  précédente est prise pour une reprise et ne donne aucun événement.
- Spotify n'indique plus quand il joue une autre édition du même morceau (`linked_from`) : le lien doit
  être celui de l'édition jouée.

## Accès

Flux OAuth 2.0 par code d'autorisation avec un client secret. PKCE n'est pas utilisé : Spotify
documente qu'un jeton obtenu avec PKCE se rafraîchit avec le seul client id, alors que `connector`
s'authentifie avec le secret. Le `state` à usage unique lié à la session protège le flux.

| Scope | Pourquoi |
| --- | --- |
| `user-library-read` | lire les titres likés |
| `user-read-currently-playing` | voir le titre en cours d'écoute |
| `playlist-modify-private` | ajouter un titre à une playlist privée |
| `playlist-modify-public` | ajouter un titre à une playlist publique |

`GET /me`, qui nomme le compte connecté, ne demande aucun scope. Un refresh token dure six mois à
partir de l'autorisation : la connexion doit alors être autorisée de nouveau.

## Déconnexion

**Limite :** Spotify ne documente aucun endpoint qui révoque un jeton. Le produit supprime ses jetons et ne
peut plus utiliser le compte, mais l'application reste affichée sur
<https://www.spotify.com/account/apps/>, où l'utilisateur peut retirer son accès.

## Listes de choix

**Pas proposées : les playlists.** Spotify exige `playlist-read-private` pour `GET /me/playlists`
([scopes](https://developer.spotify.com/documentation/web-api/concepts/scopes)), que le produit ne
demande pas : l'ajouter obligerait chaque utilisateur connecté à se reconnecter. La playlist est donnée
par son lien, son URI ou son identifiant.

## Échecs

| Réponse de Spotify | Résultat |
| --- | --- |
| 401 | le jeton est rafraîchi et la requête renvoyée une fois ; refusée encore, ou sans refresh token, la connexion doit être autorisée de nouveau |
| 429 | réessayé après `Retry-After` ; non réessayé quand le quota est épuisé |
| 5xx, erreur réseau | `provider.unavailable`, réessayé |
| tout autre statut (playlist inconnue, playlist de quelqu'un d'autre, utilisateur non inscrit) | `provider.rejected`, non réessayé |

**Limite :** Spotify n'a pas de clé d'idempotence. Un titre dont la réponse a été perdue, ou qui a reçu
une 5xx alors que Spotify l'avait ajouté, est ajouté deux fois quand il est réessayé.

## Configurer l'application

Spotify donne à une nouvelle application son mode développement, appelé désormais Personal tier :

- **le propriétaire de l'application a besoin de Spotify Premium** ;
- seuls le propriétaire et **cinq autres utilisateurs**, ajoutés sous User Management, peuvent
  l'utiliser. Toute autre personne passe l'écran de consentement, puis reçoit `403` et la connexion
  échoue.

1. Dans le [Spotify Developer Dashboard](https://developer.spotify.com/dashboard), créer une
   application avec la Web API.
2. Ajouter l'URI de redirection : la valeur de `CONNECTOR_OAUTH_REDIRECT_URL`. En HTTP simple, Spotify
   n'accepte qu'une IP de bouclage avec son port, `http://127.0.0.1:8080/api/v1/oauth/callback`, jamais
   `localhost`. Un serveur déployé demande HTTPS.
3. Mettre cette même valeur dans `server/cmd/connector/.env`, et utiliser le client web sur
   `http://127.0.0.1:8080` avec Chrome ou Firefox : le cookie de session de `localhost` n'est pas envoyé
   à `127.0.0.1`. Le lien de confirmation d'un nouveau compte mène à `localhost` : se connecter ensuite
   sur `127.0.0.1`.
4. Copier le client id et le client secret dans `SPOTIFY_CLIENT_ID` et `SPOTIFY_CLIENT_SECRET` du même
   fichier.
5. Sous User Management, ajouter le compte Spotify de chaque testeur.
