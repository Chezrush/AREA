> **Traduction** de [`docs/en/providers/discord.md`](../../en/providers/discord.md). En cas d'écart, la version anglaise fait foi.

# Discord

Code : `server/internal/connector/providers/discord/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `send_message` | réaction | `message` (1 à 2000 caractères), `mention_here` (booléen, faux par défaut) | `message_id`, `channel_id` |

La longueur du message est vérifiée de nouveau une fois les références substituées : un résultat plus
long fait échouer l'étape.

Le texte du message ne notifie jamais personne, pour qu'une valeur substituée écrite par un inconnu,
comme le titre d'une issue, ne puisse pas mentionner quelqu'un : les mentions sont désactivées
(`allowed_mentions`). Avec `mention_here: true`, `@here ` est placé avant le message et notifie les
membres en ligne. C'est un booléen pour qu'aucune référence `{{ }}`, donc aucune donnée tierce, ne
puisse l'activer. Discord autorise alors `@everyone` et `@here` ensemble, donc chaque `@` du message est
d'abord suivi d'une espace de largeur nulle (une adresse qui contient `@` est modifiée), et les mentions
d'utilisateurs et de rôles restent désactivées. Un message coupé à 2000 caractères perd sa fin. Si
`@here` s'affiche sans notifier, vérifier que le salon autorise `@everyone` à utiliser « Mentionner
@everyone, @here et tous les rôles ».

## Accès

Flux OAuth 2.0 par code d'autorisation avec PKCE. L'utilisateur choisit un serveur et un salon sur
l'écran de consentement de Discord, qui y crée un webhook entrant.

| Scope | Pourquoi |
| --- | --- |
| `webhook.incoming` | crée le webhook du salon choisi ; son URL arrive avec la réponse du jeton |
| `identify` | nomme le compte connecté dans la liste des services (`GET /users/@me`) |

**Choix : une autorisation utilisateur et un webhook, pas de bot.** Le seul composant écrit dans un
salon. Un webhook le fait sans ajouter de bot au serveur, sans jeton de bot partagé par tous les
utilisateurs du produit, et sans accès à aucun message. Le coût : un salon par connexion (se connecter
de nouveau le remplace), et aucune action qui lit Discord. Lire des messages ou suivre des membres
demanderait un jeton de bot.

**Limite :** le produit ne supprime un webhook que quand l'utilisateur déconnecte Discord. Après une
nouvelle connexion, ou une fois le compte supprimé, le précédent existe toujours dans le salon jusqu'à ce que l'utilisateur le retire
(Paramètres du serveur, Intégrations).

L'URL du webhook permet à quiconque la détient de publier dans le salon. `connector` la stocke
chiffrée, comme les jetons ; elle n'est jamais journalisée ni renvoyée à un client, et seul un webhook
de `discord.com` ou `discordapp.com` est accepté.

## Déconnexion

Le webhook est supprimé avec `DELETE /webhooks/{id}/{token}`
([webhooks](https://discord.com/developers/docs/resources/webhook#delete-webhook-with-token)), et les
jetons sont révoqués avec `POST /oauth2/token/revoke`
([OAuth2](https://discord.com/developers/docs/topics/oauth2)) : un seul révoque les deux. Les deux
requêtes partent ensemble : l'une qui échoue ou ne répond pas n'arrête pas l'autre.

## Listes de choix

**Pas proposés : les serveurs et les salons.** Lister les serveurs demande le scope `guilds`, et les
salons d'un serveur se lisent avec un bot, que le produit n'a pas. Le salon se choisit sur l'écran de
consentement de Discord, pas dans un workflow.

## Échecs

| Réponse de Discord | Résultat |
| --- | --- |
| 401 ou 404 (webhook supprimé) | le message est renvoyé une fois après un rafraîchissement, comme pour chaque fournisseur ; refusé encore, la connexion doit être autorisée de nouveau |
| 429 | réessayé après le délai que Discord indique |
| 5xx, erreur réseau | `provider.unavailable`, réessayé |
| tout autre statut | `provider.rejected`, non réessayé |

**Limite :** Discord n'a pas de clé d'idempotence pour les webhooks. Un message dont la réponse a été
perdue, ou qui a reçu une 5xx alors que Discord l'avait publié, est publié deux fois quand il est
réessayé.

## Configurer l'application

1. Dans le [Discord Developer Portal](https://discord.com/developers/applications), créer une
   application.
2. Sous OAuth2, ajouter l'URI de redirection : la valeur de `CONNECTOR_OAUTH_REDIRECT_URL`
   (en local `http://localhost:8080/api/v1/oauth/callback`).
3. Copier le client id et le client secret dans `DISCORD_CLIENT_ID` et `DISCORD_CLIENT_SECRET` de
   `server/cmd/connector/.env`.

Aucun bot et aucun intent privilégié ne sont nécessaires.
