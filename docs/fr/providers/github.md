> **Traduction** de [`docs/en/providers/github.md`](../../en/providers/github.md). En cas d'écart, la version anglaise fait foi.

# GitHub

Code : `server/internal/connector/providers/github/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `new_issue` | action, interrogée (60 s, 30 s au minimum) | `repository` (`owner/name`) | `repository`, `issue_number`, `title`, `body`, `author`, `url`, `created_at` |
| `comment_issue` | réaction | `repository`, `issue_number`, `body` | `comment_id`, `url` |

`issue_number` est un texte, pour qu'une réaction puisse le prendre dans `{{ trigger.issue_number }}`.

## Détection des nouvelles issues

`connector` lit `GET /repos/{owner}/{repo}/issues?state=all&sort=created&direction=desc`, dix éléments
par page, avec l'`ETag` de la réponse précédente dans `If-None-Match` : GitHub répond `304` quand rien
n'a changé, ce qui ne compte pas dans la limite de requêtes.

- Le curseur garde le plus grand numéro vu : GitHub numérote les issues et les pull requests d'un dépôt
  dans une seule suite croissante. Le premier passage se contente de le noter : les issues passées ne
  sont pas rejouées.
- La liste contient aussi les pull requests, qui sont écartées.
- Un événement est identifié par l'`id` de l'issue.
- Un passage renvoie au plus dix issues et demande à être rappelé pour le reste.

**Limites :** un passage lit au plus dix pages. Au-delà de 100 issues et pull requests ouvertes entre
deux passages, les plus anciennes sont sautées. Un élément supprimé ou transféré pendant la lecture de
plusieurs pages peut faire manquer une issue au passage. Une page plus grande que
`CONNECTOR_PROVIDER_MAX_RESPONSE_BYTES` est refusée et non réessayée.

## Accès

Flux OAuth 2.0 par code d'autorisation avec PKCE, au moyen d'une OAuth App.

| Scope | Pourquoi |
| --- | --- |
| `public_repo` | commenter les issues des dépôts publics |

C'est le scope le plus étroit qui permet un commentaire. **Les dépôts privés ne sont pas accessibles :**
ils demandent `repo`, qui donne aussi un accès complet à leur code. `GET /user`, qui nomme le compte
connecté, ne demande aucun scope. Une OAuth App a été choisie pour le MVP ; une GitHub App donnerait
des permissions plus fines par dépôt.

Une organisation qui restreint les OAuth Apps refuse le commentaire (403) tant que son propriétaire
n'a pas approuvé l'application.

Les jetons d'une OAuth App n'expirent pas, sauf si l'application le choisit ; GitHub annonce que les
applications enregistrées à partir du 5 janvier 2027 n'auront plus que des jetons qui expirent. GitHub
révoque aussi un jeton inutilisé pendant un an, et garde au plus dix jetons par utilisateur,
application et scope : autoriser de nouveau au-delà révoque le plus ancien. Un jeton révoqué se
découvre quand GitHub le refuse (401) : la connexion doit alors être autorisée de nouveau.

## Déconnexion

Le jeton est supprimé chez GitHub avec `DELETE /applications/{client_id}/token`
([autorisations OAuth](https://docs.github.com/en/rest/apps/oauth-applications)).

**Choix : le jeton, pas l'autorisation.** `DELETE /applications/{client_id}/grant` retirerait aussi les
jetons d'un autre compte du produit relié au même compte GitHub. Le coût : l'application reste affichée
dans les paramètres de GitHub (Applications, Authorized OAuth Apps), où l'utilisateur peut la retirer.

## Listes de choix

| Source | Endpoint | Notes |
| --- | --- | --- |
| `github.repositories` | `GET /user/repos` | les dépôts publics de l'utilisateur, ceux auxquels il collabore et ceux de ses organisations, le dernier poussé d'abord, sans ceux qui sont archivés, désactivés ou dont les issues sont coupées ; `repository` les propose |
| `github.labels` | `GET /repos/{owner}/{repo}/labels` | le parent est un dépôt ; aucun composant n'a encore de paramètre label |

Les deux ne demandent rien de plus que `public_repo`. Un dépôt qui n'est pas à l'utilisateur se saisit.

## Échecs

| Réponse de GitHub | Résultat |
| --- | --- |
| 401 | le jeton est rafraîchi et la requête renvoyée une fois ; refusée encore, ou sans refresh token, la connexion doit être autorisée de nouveau |
| 429, ou 403 pour une limite de requêtes | réessayé après le délai que GitHub indique, une minute sans délai |
| 5xx, erreur réseau | `provider.unavailable`, réessayé |
| tout autre statut (dépôt absent ou renommé, issues désactivées, issue verrouillée) | `provider.rejected`, non réessayé |

**Limite :** GitHub n'a pas de clé d'idempotence pour les commentaires, donc `run_id:node_id` ne peut
pas être respectée. Un commentaire dont la réponse a été perdue, ou qui a reçu une 5xx alors que GitHub
l'avait publié, est publié deux fois quand il est réessayé.

## Configurer l'application

1. Sur GitHub, Settings, Developer settings, OAuth Apps, créer une application.
2. Mettre comme authorization callback URL la valeur de `CONNECTOR_OAUTH_REDIRECT_URL`
   (en local `http://localhost:8080/api/v1/oauth/callback`).
3. Copier le client id et un nouveau client secret dans `GITHUB_CLIENT_ID` et `GITHUB_CLIENT_SECRET`
   de `server/cmd/connector/.env`.

GitHub Actions refuse les secrets dont le nom commence par `GITHUB_` : un déploiement définit ces deux
variables sur le serveur, ou les stocke sous un autre nom.
