> **Traduction** de [`docs/en/providers/google.md`](../../en/providers/google.md). En cas d'écart, la version anglaise fait foi.

# Google

Code : `server/internal/connector/providers/google/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `new_email` | action, interrogée (60 s, 30 s au minimum) | aucun | `message_id`, `from`, `subject`, `received_at` |
| `create_event` | réaction | `title`, `start` (`2026-12-31T09:00:00+01:00`), `duration_minutes` (30 si vide), `description` | `event_id`, `url` |

L'événement est créé dans l'agenda principal de l'utilisateur connecté. `start` accepte une référence
comme `{{ trigger.received_at }}`.

## Détection des nouveaux emails

`connector` lit l'historique de la boîte (`users.history.list`), limité aux messages ajoutés à la
boîte de réception, puis les en-têtes `From` et `Subject` de chacun. Le corps d'un email n'est jamais
lu. Le curseur est un identifiant d'historique. Le premier passage se contente de le noter : les emails
déjà présents ne sont pas rejoués. L'identifiant externe d'un événement est l'identifiant du message.

**Limites :**

- Un passage lit une vingtaine d'emails ; les suivants arrivent aux passages suivants.
- Gmail garde l'historique pendant une durée limitée, environ une semaine ou plus. Un passage qui
  demande un historique disparu repart de maintenant : les emails reçus entre-temps ne sont pas
  signalés.
- Un email supprimé avant que le passage le lise ne donne aucun événement.
- Un en-tête encodé dans un autre jeu de caractères qu'UTF-8, ISO-8859-1 ou US-ASCII est publié tel
  qu'il a été reçu (`=?…?=`).

## Idempotence

L'identifiant de l'événement est un SHA-256 de la clé d'idempotence de l'étape. Google refuse un second
événement de même identifiant (`409`) : `connector` lit alors le premier et renvoie son lien, donc un
nouvel essai ne crée pas de doublon. Si cet événement a été supprimé entre-temps, son identifiant reste
pris : l'étape échoue (`provider.rejected`) et aucun événement n'est créé. Google documente qu'il ne
garantit pas de détecter chaque collision au moment de la création.

## Accès

Flux OAuth 2.0 par code d'autorisation avec PKCE et un client secret. `access_type=offline` demande un
refresh token, et `prompt=consent` le redemande à chaque nouvelle autorisation.

| Scope | Pourquoi |
| --- | --- |
| `https://www.googleapis.com/auth/gmail.metadata` | lister les nouveaux emails, lire leurs en-têtes et l'adresse du compte ; aucun accès à leur contenu |
| `https://www.googleapis.com/auth/calendar.events.owned` | créer des événements dans les agendas dont l'utilisateur est propriétaire |

L'utilisateur doit accorder les deux sur l'écran de consentement. Sans Gmail, la connexion échoue ;
sans Calendar, elle réussit, et `create_event` est refusé tant que le service n'est pas connecté de
nouveau.

## Déconnexion

L'accès est retiré avec `POST https://oauth2.googleapis.com/revoke`
([révoquer un jeton](https://developers.google.com/identity/protocols/oauth2/web-server#tokenrevoke)),
avec le refresh token quand il existe.

**Limite :** Google retire toutes les permissions que le compte a données au projet Google Cloud. Un autre
compte du produit relié au même compte Google doit alors l'autoriser de nouveau.

## Listes de choix

`google.mail_labels` liste les libellés de la boîte (`GET /gmail/v1/users/me/labels`, permis avec
`gmail.metadata`), ceux de Gmail compris. La valeur est l'identifiant du libellé. Aucun composant n'a
encore de paramètre libellé.

**Pas proposés : les agendas.** `calendarList.list` n'accepte aucun des scopes ci-dessus. Il faut au
moins `calendar.calendarlist.readonly`, et chaque utilisateur connecté devrait se reconnecter.
`create_event` écrit dans l'agenda principal.

## Échecs

| Réponse de Google | Résultat |
| --- | --- |
| 401 | le jeton est rafraîchi et la requête renvoyée une fois ; refusée encore, la connexion doit être autorisée de nouveau |
| `invalid_grant` lors d'un rafraîchissement (jeton expiré ou révoqué) | la connexion doit être autorisée de nouveau |
| 429, ou 403 avec une raison de quota ou de limite de requêtes (`quotaExceeded`, `rateLimitExceeded`, `userRateLimitExceeded`, `dailyLimitExceeded`, `RATE_LIMIT_EXCEEDED`, `RESOURCE_EXHAUSTED`) | réessayé après `Retry-After`, ou 30 s |
| 5xx, erreur réseau | `provider.unavailable`, réessayé |
| tout autre statut, ou 403 pour une autre raison (`insufficientPermissions`, API non activée) | `provider.rejected`, non réessayé |

## Configurer l'application

Cela se fait une fois à la main dans la [Google Cloud Console](https://console.cloud.google.com) ;
rien dans le dépôt ne le fait.

1. Créer un projet et activer la **Gmail API** et la **Google Calendar API**.
2. Configurer l'écran de consentement OAuth (utilisateurs externes) et déclarer les deux scopes
   ci-dessus.
3. Créer un client OAuth de type *Web application*, avec la valeur de `CONNECTOR_OAUTH_REDIRECT_URL`
   comme URI de redirection autorisée.
4. Copier le client id et le client secret dans `GOOGLE_CLIENT_ID` et `GOOGLE_CLIENT_SECRET` de
   `server/cmd/connector/.env`.
5. Ajouter le compte Google de chaque testeur sous *Test users*.

**Tant que l'application n'est pas vérifiée** par Google :

- seuls les utilisateurs de test déclarés peuvent se connecter (100 au plus) ;
- avec le statut de publication *Testing*, un refresh token expire après **7 jours** : le service
  doit alors être connecté de nouveau ;
- `gmail.metadata` est un scope restreint : ouvrir l'application à tous demande la vérification de
  Google, avec une évaluation de sécurité.
