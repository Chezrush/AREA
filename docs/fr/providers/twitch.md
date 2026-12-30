> **Traduction** de [`docs/en/providers/twitch.md`](../../en/providers/twitch.md). En cas d'écart, la version anglaise fait foi.

# Twitch

Code : `server/internal/connector/providers/twitch/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `stream_online` | action, interrogée (60 s, 30 s au minimum) | aucun | `channel`, `channel_login`, `title`, `game`, `url`, `started_at` |
| `new_follower` | action, interrogée (60 s, 30 s au minimum) | aucun | `follower`, `follower_login`, `followed_at` |
| `send_chat_message` | réaction | `channel` (le nom dans l'adresse de la chaîne), `message` (500 caractères au plus) | `message_id` |
| `update_channel` | réaction | `title` (140 caractères au plus), `category` (son nom exact, inchangée si vide) | `title`, `category`, `url` |

`channel` est le nom affiché, `channel_login` le nom utilisé dans l'adresse de la chaîne.

## Détection d'une chaîne qui passe en direct

`connector` lit les directs en cours des chaînes que l'utilisateur suit (`GET /streams/followed`), cent
par page. Le curseur garde les identifiants des directs en cours au passage précédent, et un direct dont
l'identifiant est nouveau donne un événement. Le premier passage se contente de les noter : un direct
déjà commencé n'est pas signalé. Le curseur garde aussi le moment de ce premier passage, et un direct
commencé avant n'est jamais signalé, même si une réponse de Twitch l'oublie et que la suivante le remet.
Quand cela arrive à un direct déjà signalé, `engine` écarte le deuxième événement : son identifiant
externe est celui du direct.

**Limites :**

- Twitch ne regarde que les 2 000 premières chaînes que l'utilisateur suit.
- Suivre une chaîne déjà en direct donne un événement au passage suivant, si son direct a commencé après
  le premier passage de l'action.
- Un direct qui commence et se termine entre deux passages n'est pas vu.
- Le titre et la catégorie sont ceux du premier passage qui voit le direct.

## Détection d'un nouveau follower

`connector` lit les followers de la chaîne de l'utilisateur (`GET /channels/followers`), les plus récents
d'abord. Le curseur garde le moment du follow le plus récent vu, et qui a suivi la chaîne dans cette
seconde. Le premier passage se contente de le noter : les followers existants ne sont pas rejoués. Une
personne qui part puis suit de nouveau la chaîne est un nouvel événement.

Sans le scope `moderator:read:followers`, Twitch ne refuse pas la requête : il répond 200 avec une liste
vide et le total. Le passage vérifie donc d'abord les scopes du jeton, et une liste vide avec un total
supérieur à zéro est une réponse illisible : elle ne devient jamais le point de départ.

**Limites :** un passage lit au plus cinq pages, donc au-delà de 500 follows entre deux passages, les
plus anciens sont sautés. Une personne qui part pendant la lecture de plusieurs pages peut en faire
manquer une au passage.

## Messages dans un chat

Le message est posté par l'utilisateur connecté, avec ses droits dans ce chat (`POST /chat/messages`).
Twitch peut accepter la requête et écarter quand même le message (`is_sent` est faux) : bannissement, chat
réservé aux followers ou aux abonnés, AutoMod. L'étape échoue alors (`provider.rejected`). `connector`
garde sur son erreur le code que donne Twitch, mais ni ses journaux ni l'historique ne le montrent encore.
En mode lent, le message est réessayé après 120 s, la plus longue attente qu'un chat peut demander.

**Limites :**

- Twitch n'a pas de clé d'idempotence. Un message dont la réponse s'est perdue, ou qui a reçu une 5xx alors
  que Twitch l'avait posté, est posté deux fois quand il est réessayé. Dans les 30 secondes, Twitch écarte
  le deuxième (`msg_duplicate`), et l'étape échoue alors que le premier est là.
- Twitch accepte 20 messages par 30 secondes d'un compte, et un par seconde dans une chaîne ; 100 par
  30 secondes là où le compte est le diffuseur, un modérateur ou un VIP. Au-delà, il ignore les messages du
  compte pendant une heure, sauf là où il a l'un de ces rôles. `connector` ne compte pas les messages : un
  workflow lancé très souvent peut atteindre cette limite.
- Pendant une session de Shared Chat, le message part vers toutes les chaînes de la session. Twitch ne
  laisse pas une application changer cela pour un message envoyé au nom d'un utilisateur.

## Titre et catégorie de la chaîne

La catégorie est demandée par son nom exact (`GET /games`), puis cherchée (`GET /search/categories`) pour
un nom écrit avec une autre casse. Seule celle dont le nom entier correspond est acceptée. Une catégorie inconnue est refusée
(`workflow.invalid_param`) quand l'étape s'exécute, avant tout changement : enregistrer un workflow
n'appelle pas Twitch. Le titre et la catégorie changent ensuite en une seule requête
(`PATCH /channels`). La répéter laisse la chaîne dans le même état, donc un nouvel essai est sans
danger. Le titre change aussi quand la chaîne n'est pas en direct : c'est alors celui du prochain direct.

## Accès

Flux OAuth 2.0 par code d'autorisation avec un client secret, envoyé dans le corps de la demande de
jeton. PKCE n'est pas utilisé : Twitch ne le documente que pour les applications qui ne peuvent pas
garder un secret. Le `state` à usage unique lié à la session protège le flux.

| Scope | Pourquoi |
| --- | --- |
| `user:read:follows` | voir quelles chaînes suivies sont en direct |
| `moderator:read:followers` | lire qui suit la chaîne de l'utilisateur ; sans lui, Twitch ne donne que leur nombre |
| `user:write:chat` | écrire dans un chat au nom de l'utilisateur |
| `channel:manage:broadcast` | changer le titre et la catégorie de la chaîne de l'utilisateur |

Chaque scope sert un composant ci-dessus. Twitch prévient qu'il peut suspendre une application qui en
demande plus qu'elle n'en utilise. Nommer le compte connecté ne demande aucun scope.

**Validation des jetons.** Twitch impose à une application qui garde des jetons de les valider à son
démarrage puis toutes les heures (`GET https://id.twitch.tv/oauth2/validate`), et le contrôle.
`connector` valide le jeton avant chaque passage et chaque réaction, donc bien plus souvent qu'une fois
par heure pour une connexion utilisée par une action active. La réponse donne aussi le client id et
l'identifiant d'utilisateur que demande chaque requête de l'API, et les scopes que l'utilisateur a
accordés. **Limite :** une connexion que rien n'utilise n'est validée qu'à sa prochaine utilisation.

Un jeton d'accès dure quelques heures (`expires_in`) et est rafraîchi avant son expiration. Le refresh token n'a
pas d'expiration pour une application qui a un secret ; il cesse de fonctionner quand l'utilisateur
change son mot de passe ou déconnecte l'application.

## Échecs

| Réponse de Twitch | Résultat |
| --- | --- |
| 401 (jeton révoqué ou expiré), jeton sans le scope dont le composant a besoin, ou rafraîchissement refusé avec `Invalid refresh token` ou 401 | la connexion doit être autorisée de nouveau |
| 429 | réessayé une fois le quota rechargé (`Ratelimit-Reset`), ou après 30 s |
| 5xx, erreur réseau, réponse illisible | `provider.unavailable`, réessayé |
| tout autre statut | `provider.rejected`, non réessayé |

L'API donne à chaque utilisateur un quota de points rechargé chaque minute ; une requête coûte un point.

## Déconnexion

Le produit supprime ses jetons et met en pause les workflows qui utilisent le service.

**Limite :** le produit ne demande pas à Twitch de révoquer le jeton. L'utilisateur peut retirer l'accès dans les
paramètres de son compte Twitch, sous « Connexions ».

## Configurer l'application

Cela se fait une fois à la main dans la [Twitch Developer Console](https://dev.twitch.tv/console) ; rien
dans le dépôt ne le fait. Le compte propriétaire de l'application a besoin de l'authentification à deux
facteurs.

1. Sous *Applications*, enregistrer une application. Son nom doit être unique sur Twitch, et les
   utilisateurs le voient.
2. Mettre dans *OAuth Redirect URL* la valeur de `CONNECTOR_OAUTH_REDIRECT_URL` (en local
   `http://localhost:8080/api/v1/oauth/callback`), et ajouter celle de chaque serveur déployé. Les
   clients web et mobile la partagent : le fournisseur répond toujours au serveur.
3. Choisir une catégorie et le type de client *Confidential* : une application publique n'a pas de
   secret.
4. Copier le client id et un nouveau secret dans `TWITCH_CLIENT_ID` et `TWITCH_CLIENT_SECRET` de
   `server/cmd/connector/.env`. Un nouveau secret annule aussitôt le précédent.

Les scopes ne se déclarent pas dans la console : ils sont demandés quand un utilisateur se connecte.
