> **Traduction** de [`docs/en/providers/github.md`](../../en/providers/github.md). En cas d'écart, la version anglaise fait foi.

# GitHub

Code : `server/internal/connector/providers/github/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `new_issue` | action, interrogée (60 s, 30 s au minimum) | `repository` (`owner/name`) | `repository`, `issue_number`, `title`, `body`, `author`, `url`, `created_at` |
| `new_pull_request` | action, interrogée (60 s, 30 s au minimum) | `repository` | `repository`, `pull_request_number`, `title`, `body`, `author`, `base`, `head`, `url`, `created_at` |
| `new_commit` | action, interrogée (60 s, 30 s au minimum) | `repository`, `branch` (celle par défaut si vide) | `repository`, `sha`, `author`, `message` (première ligne), `url`, `committed_at` |
| `new_release` | action, interrogée (60 s, 30 s au minimum) | `repository` | `repository`, `tag`, `name`, `body`, `prerelease`, `author`, `url`, `published_at` |
| `comment_issue` | réaction | `repository`, `issue_number`, `body` | `comment_id`, `url` |
| `create_issue` | réaction | `repository`, `title` (256 caractères au plus), `body` (facultatif) | `issue_number`, `url` |
| `add_label` | réaction | `repository`, `issue_number` (d'une issue ou d'une pull request), `label` | `label` |

`issue_number` est un texte, pour qu'une réaction puisse le prendre dans `{{ trigger.issue_number }}`.
`pull_request_number` aussi : GitHub l'accepte là où il demande un numéro d'issue.

## Détection des nouvelles issues et pull requests

`connector` lit `GET /repos/{owner}/{repo}/issues?state=all&sort=created&direction=desc`, dix éléments
par page, avec l'`ETag` de la réponse précédente dans `If-None-Match` : GitHub répond `304` quand rien
n'a changé, ce qui ne compte pas dans la limite de requêtes.

- Le curseur garde le plus grand numéro vu : GitHub numérote les issues et les pull requests d'un dépôt
  dans une seule suite croissante. Le premier passage se contente de le noter : les issues passées ne
  sont pas rejouées.
- La liste contient aussi les pull requests, qui sont écartées.
- Un événement est identifié par l'`id` de l'issue ou de la pull request.
- Un passage en renvoie au plus dix et demande à être rappelé pour le reste.
- Une réponse qui n'est pas une liste ne démarre rien : un point de départ pris d'elle signalerait tous
  les éléments passés.

Les pull requests sont lues de la même façon avec `GET /repos/{owner}/{repo}/pulls`, qui donne leurs
branches (`base` et `head`). Un brouillon est signalé à son ouverture, et pas de nouveau quand il est prêt
à être relu.

**Limites :** un passage lit au plus dix pages de dix. Au-delà de 100 issues et pull requests ouvertes entre
deux passages, les plus anciennes sont sautées. Un élément supprimé ou transféré pendant la lecture de
plusieurs pages peut en faire manquer un au passage. Une page plus grande que
`CONNECTOR_PROVIDER_MAX_RESPONSE_BYTES` est refusée et non réessayée.

## Détection des nouveaux commits

Le curseur garde le dernier commit vu sur la branche. `connector` demande la tête de la branche
(`GET /repos/{owner}/{repo}/commits?per_page=1`, avec son `ETag`). Si elle a bougé, il compare les deux
commits (`GET /repos/{owner}/{repo}/compare/{last}...{head}`), ce qui donne tous les commits que la
branche n'avait pas, du plus ancien au plus récent. Une fusion signale donc les commits de la branche
fusionnée, même plus anciens que le dernier vu, puis le sien.

- Le premier passage se contente de noter la tête. Dans un dépôt sans commit, il note cela, et les premiers
  commits sont signalés.
- Un événement est identifié par le dépôt, la branche et le `sha`.
- `author` est le compte GitHub, ou le nom écrit dans le commit quand aucun compte n'a son adresse.
- GitHub ne dit pas quand un commit a été poussé. `committed_at` est la date écrite dans le commit.
- La comparaison se termine par les changements des fichiers, parfois très gros : ils ne sont pas lus.

**Push forcé.** Un rebase ou un commit amendé donne un nouveau `sha` à un commit déjà signalé. Après un push
forcé, `connector` compare dans l'autre sens pour lister les commits que le push a retirés, et écarte chaque
commit qui a le même auteur, la même adresse et la même date d'auteur que l'un d'eux : Git les garde quand
il réécrit un commit. Les autres commits sont signalés.

**Limites :**

- Quand la branche avance de plus de 250 commits, les plus anciens sont sautés, par pages entières de
  cinquante. Les premiers commits d'un dépôt vide sont limités à cinquante.
- Un push forcé est comparé aux 250 commits les plus récents qu'il a retirés. Un nouveau commit écrit par la
  même personne dans la même seconde qu'un commit retiré est pris pour lui : seul un script va aussi vite.
- Une comparaison est lue jusqu'à 5 Mio. Au-delà, pour des commits qui changent de très gros fichiers, le suivi
  reste où il est et ne signale plus rien.
- Quand GitHub ne connaît plus le dernier commit vu, ou ne trouve pas d'historique commun, le suivi repart
  de la tête de la branche : ce qui a été poussé entre-temps n'est pas signalé.
- Un commit poussé puis retiré avant le passage suivant ne donne aucun événement.

## Détection des nouvelles releases

`connector` lit `GET /repos/{owner}/{repo}/releases`, dix releases par page et cinq pages, chacune avec son
propre `ETag`. GitHub ne les trie pas par date de publication : un brouillon écrit il y a longtemps peut être
publié aujourd'hui, loin du haut de la liste. Le curseur garde donc les releases déjà vues, et la date de la
dernière publiée avant le suivi, qui distingue d'une nouvelle release une ancienne qui remonte après une
suppression.

- Le premier passage se contente de noter les releases. Un événement est identifié par l'`id` de la release.
- Les brouillons, que GitHub ne montre qu'à qui peut pousser, sont ignorés jusqu'à leur publication. Les
  préversions sont signalées, avec `prerelease` à vrai.
- `name` est le tag quand la release n'a pas de nom. `body` est le début des notes, 1 000 caractères au plus.

**Limites :**

- Une release publiée au-delà des cinquante premières que GitHub liste ne donne aucun événement.
- GitHub décrit chaque fichier d'une release dans la liste. Quand dix releases dépassent les 5 Mio que
  `connector` lit, il les lit ensuite deux par deux, donc les dix premières que GitHub liste.

## Ouvrir une issue

Un titre fait seulement d'espaces est refusé à l'enregistrement du workflow. La même vérification repasse
avec les valeurs des références, et un retour à la ligne dans le titre devient une espace. L'issue est
ouverte au nom de l'utilisateur connecté. GitHub interprète son texte comme du Markdown : un `@nom` venu
d'une référence prévient cette personne.

## Ajouter un label

GitHub crée un label qui n'existe pas quand on l'ajoute à une issue. `connector` le cherche donc d'abord
(`GET /repos/{owner}/{repo}/labels/{name}`) : un label inconnu fait échouer l'étape (`provider.rejected`,
statut 404) et rien n'est créé. La casse est ignorée, et `label` est le nom tel que le dépôt l'écrit.

Ajouter un label déjà présent ne change rien, donc un nouvel essai n'a pas d'autre effet. Si quelqu'un a
retiré le label entre deux essais, le second le remet. Le compte connecté doit avoir le droit d'étiqueter les
issues du dépôt ; l'étape échoue quand GitHub ne liste pas le label parmi ceux de l'issue.

**Limite :** un label supprimé entre la vérification et l'ajout est recréé par GitHub.

## Accès

Flux OAuth 2.0 par code d'autorisation avec PKCE, au moyen d'une OAuth App.

| Scope | Pourquoi |
| --- | --- |
| `public_repo` | lire les dépôts publics, ouvrir des issues, les commenter et les étiqueter |

C'est le scope le plus étroit qui permet une issue, un commentaire ou un label. **Les dépôts privés ne sont pas accessibles :**
ils demandent `repo`, qui donne aussi un accès complet à leur code. `GET /user`, qui nomme le compte
connecté, ne demande aucun scope. Une OAuth App a été choisie pour le MVP ; une GitHub App donnerait
des permissions plus fines par dépôt.

Une organisation qui restreint les OAuth Apps refuse ces écritures (403) tant que son propriétaire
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
| `github.labels` | `GET /repos/{owner}/{repo}/labels` | le parent est un dépôt ; `label` de `add_label` les propose |

Les deux ne demandent rien de plus que `public_repo`. Un dépôt qui n'est pas à l'utilisateur se saisit.

## Échecs

| Réponse de GitHub | Résultat |
| --- | --- |
| 401 | le jeton est rafraîchi et la requête renvoyée une fois ; refusée encore, ou sans refresh token, la connexion doit être autorisée de nouveau |
| 429, ou 403 pour une limite de requêtes | réessayé après le délai que GitHub indique, une minute sans délai |
| 5xx, erreur réseau | `provider.unavailable`, réessayé |
| tout autre statut (dépôt absent, privé ou renommé, branche ou label absent, issues désactivées, issue verrouillée) | `provider.rejected`, non réessayé |

**Limite :** GitHub n'a pas de clé d'idempotence pour les commentaires ni pour les issues, donc
`run_id:node_id` ne peut pas être respectée. Un commentaire ou une issue dont la réponse a été perdue, ou
qui a reçu une 5xx alors que GitHub l'avait créé, est créé deux fois quand l'étape est réessayée.

## Configurer l'application

1. Sur GitHub, Settings, Developer settings, OAuth Apps, créer une application.
2. Mettre comme authorization callback URL la valeur de `CONNECTOR_OAUTH_REDIRECT_URL`
   (en local `http://localhost:8080/api/v1/oauth/callback`).
3. Copier le client id et un nouveau client secret dans `GITHUB_CLIENT_ID` et `GITHUB_CLIENT_SECRET`
   de `server/cmd/connector/.env`.

GitHub Actions refuse les secrets dont le nom commence par `GITHUB_` : un déploiement définit ces deux
variables sur le serveur, ou les stocke sous un autre nom.
