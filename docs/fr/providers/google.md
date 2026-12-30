> **Traduction** de [`docs/en/providers/google.md`](../../en/providers/google.md). En cas d'écart, la version anglaise fait foi.

# Google

Code : `server/internal/connector/providers/google/`.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `new_email` | action, interrogée (60 s, 30 s au minimum) | aucun | `message_id`, `from`, `subject`, `received_at` |
| `event_starting` | action, interrogée (60 s, 30 s au minimum) | `lead_minutes` (5 à 1 440, 15 si vide) | `event_id`, `title`, `start`, `end`, `location`, `url` |
| `new_file` | action, interrogée (60 s, 30 s au minimum) | `folder` (la fin de l'adresse du dossier, ou `root` pour Mon Drive) | `file_id`, `name`, `type` (type MIME), `url`, `created_at` |
| `create_event` | réaction | `title`, `start` (`2026-12-31T09:00:00+01:00`), `duration_minutes` (30 si vide), `description` | `event_id`, `url` |
| `send_email` | réaction | `to` (dix adresses au plus, séparées par des virgules), `subject`, `body` (texte simple) | `message_id` |
| `append_row` | réaction | `spreadsheet` (la partie de son adresse après `/d/`), `sheet` (nom de l'onglet), `value_1` à `value_8`, `interpret_values` (désactivé si vide) | `range` |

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

## Détection des événements qui vont commencer

À chaque passage, `connector` lit l'agenda principal (`events.list`) de maintenant à `lead_minutes` plus tard,
chaque occurrence d'un événement récurrent à part. Un événement est signalé une fois, quand il entre dans
cette période.

- Google compare et `connector` publie des instants, pas des heures locales : `start` et `end` sont en UTC,
  quel que soit le fuseau de l'agenda ou de l'événement. Un changement d'heure ne décale rien.
- Un événement est identifié par son identifiant et son début. S'il est déplacé, il est signalé de nouveau
  avant son nouveau début.
- Sont laissés de côté : les événements qui durent des journées entières, les annulés, ceux que l'utilisateur
  a refusés, les lieux de travail, les absences et les anniversaires.
- Le premier passage ne signale rien. Un événement déjà dans le délai arrive au deuxième.

**Limites :**

- Un événement créé ou déplacé moins d'un intervalle avant son début peut être manqué, comme celui qui
  commence pendant que Google ou AREA est indisponible : un événement commencé n'est plus signalé.
- Un passage lit cinq pages de cent événements, les plus proches ; les suivants arrivent avec le temps.
- Seul l'agenda principal est lu.

## Détection des nouveaux fichiers

À chaque passage, `connector` vérifie que le dossier est là, puis liste ses fichiers (`files.list`), les
derniers créés en premier. Le curseur garde les identifiants déjà vus : un fichier déplacé dans le dossier est
donc signalé comme nouveau, même s'il est ancien. Seule la description des fichiers est lue, jamais leur
contenu.

- Le premier passage se contente de noter les fichiers. Un événement est identifié par le dossier et le fichier.
- Un fichier qui quitte le dossier et y revient n'est pas signalé de nouveau, pas plus qu'un fichier renommé
  ou modifié.
- Les sous-dossiers et leur contenu sont laissés de côté.
- Un dossier absent, à la corbeille ou invisible pour l'utilisateur fait refuser le passage. Une liste que
  Google dit incomplète n'est pas utilisée : le passage est réessayé.

**Limites :**

- Au-delà de 500 fichiers dans le dossier, seuls les 500 derniers créés sont suivis : un fichier plus ancien
  qu'on y déplace n'est pas signalé.
- Un fichier qui reste moins d'un intervalle dans le dossier ne donne aucun événement.
- Les dossiers des Drive partagés ne sont pas pris en charge.

## Idempotence

L'identifiant de l'événement est un SHA-256 de la clé d'idempotence de l'étape. Google refuse un second
événement de même identifiant (`409`) : `connector` lit alors le premier et renvoie son lien, donc un
nouvel essai ne crée pas de doublon. Si cet événement a été supprimé entre-temps, son identifiant reste
pris : l'étape échoue (`provider.rejected`) et aucun événement n'est créé. Google documente qu'il ne
garantit pas de détecter chaque collision au moment de la création.

Gmail n'a pas de clé d'idempotence pour un email. Un `send_email` dont la réponse a été perdue, ou qui a reçu une
5xx alors que Gmail l'avait envoyé, envoie **un second email** quand l'étape est réessayée.
Google Sheets n'en a pas non plus pour une ligne : `append_row` ajoute alors **une seconde ligne**.

## Envoyer un email

L'email part de l'adresse Gmail de l'utilisateur connecté ; Gmail ajoute l'expéditeur et la date.

- `to` accepte des adresses simples (`ada@example.com`), pas `Ada <ada@example.com>` : le `from` de `new_email` ne
  peut pas être utilisé tel quel. Une adresse dans un autre alphabet est refusée.
- Un retour à la ligne ou un autre caractère de contrôle dans `subject` est refusé à l'enregistrement du
  workflow, et de nouveau à l'exécution de l'étape, avec les valeurs des références. L'objet et le texte sont
  ensuite encodés : aucun ne peut ajouter un en-tête ou un destinataire.
- Un email accepté par Gmail peut encore ne pas être distribué. Gmail le dit dans la boîte de l'utilisateur, et
  l'étape reste un succès.

## Ajouter une ligne à une feuille

La ligne va après le dernier tableau de l'onglet (`spreadsheets.values.append`), dans une nouvelle ligne, à
partir de la première colonne de ce tableau. Une valeur absente au milieu donne une cellule vide. Une ligne sans
aucune valeur est refusée.

**Mettre un en-tête à l'onglet.** Google trouve le tableau à partir des cellules remplies. Dans un onglet vide,
une première ligne sans `value_1` donne un tableau qui commence à la deuxième colonne, et les lignes suivantes y
commencent aussi. Une première ligne avec un titre au-dessus de chaque colonne utilisée l'évite.

**Formules.** Les valeurs viennent souvent d'inconnus : l'objet d'un email, le titre d'une issue. Une cellule qui
commence par `=`, `+`, `-` ou `@` pourrait exécuter une formule et envoyer ailleurs le contenu de la feuille. Les
valeurs sont donc stockées comme du texte (`valueInputOption=RAW`), `=1+1` compris ; un nombre ou une date est
alors du texte aussi. Avec `interpret_values`, Google lit chaque valeur comme si l'utilisateur l'avait tapée :
c'est prévu pour des valeurs que l'utilisateur maîtrise.

**Limites :**

- Le texte d'une cellule peut redevenir une formule quand la feuille est exportée en CSV et ouverte dans un autre
  logiciel.
- Seules les feuilles Google Sheets sont prises en charge, pas un fichier Excel rangé dans Drive.

**Pourquoi ce scope.** `drive.file` n'ouvre que les fichiers que l'utilisateur choisit dans une fenêtre de Google,
que les clients n'ont pas. `spreadsheets` est l'autre scope le plus étroit qui permet d'écrire dans une feuille de
l'utilisateur.

## Accès

Flux OAuth 2.0 par code d'autorisation avec PKCE et un client secret. `access_type=offline` demande un
refresh token, et `prompt=consent` le redemande à chaque nouvelle autorisation.

| Scope | Pourquoi |
| --- | --- |
| `https://www.googleapis.com/auth/gmail.metadata` | lister les nouveaux emails, lire leurs en-têtes et l'adresse du compte ; aucun accès à leur contenu |
| `https://www.googleapis.com/auth/calendar.events.owned` | créer des événements dans les agendas dont l'utilisateur est propriétaire, lire ceux qui vont commencer dans le principal |
| `https://www.googleapis.com/auth/drive.metadata.readonly` | lister les fichiers d'un dossier : noms, types et dates, aucun accès à leur contenu |
| `https://www.googleapis.com/auth/gmail.send` | envoyer des emails ; aucun accès à la boîte |
| `https://www.googleapis.com/auth/spreadsheets` | ajouter une ligne à une feuille ; le scope permet aussi de lire et de modifier toutes les feuilles de l'utilisateur, ce qu'AREA ne fait pas |

L'utilisateur devrait tous les accorder sur l'écran de consentement. Sans Gmail, la connexion échoue ; sans un
autre, elle réussit, et les composants qui en ont besoin sont refusés tant que le service n'est pas connecté de
nouveau : `create_event` et `event_starting` pour Calendar, `new_file` pour Drive, `send_email` pour l'envoi
d'emails, `append_row` pour Sheets. `calendar.events.owned` suffit pour lire les événements : aucun scope plus large
n'est demandé.

**Pourquoi un scope restreint pour Drive.** `drive.file`, qui n'est pas restreint, ne montre que les fichiers que
l'utilisateur choisit un par un ou qu'AREA a créés : il ne permet pas de voir un nouveau fichier dans un
dossier. `drive.metadata.readonly` est le scope le plus étroit qui le permet. Google le classe comme restreint,
comme `gmail.metadata`, qui demande déjà la même vérification.

**Un service connecté avant l'ajout d'un scope** garde les scopes que l'utilisateur avait accordés. Ce qu'il
faisait déjà continue. Un composant qui a besoin du nouveau scope reçoit une 403 (`insufficientPermissions` ou
`ACCESS_TOKEN_SCOPE_INSUFFICIENT`), avec un message qui dit de connecter le service de nouveau :

- une réaction échoue (`provider.rejected`, non réessayée), et l'exécution montre la raison ;
- l'interrogation d'une action est refusée. `engine` le journalise et recommence à l'intervalle suivant, mais
  **l'utilisateur n'est pas prévenu** : le workflow reste actif sans aucune exécution.

Le remède est de connecter le service de nouveau : Google demande alors tous les scopes. Pour prévenir
l'utilisateur, comparer les `permissions` du service dans `/about.json` avec celles de la connexion (`GET /v1/connections`).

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
| tout autre statut, ou 403 pour une autre raison (`insufficientPermissions`, API non activée) | `provider.rejected`, non réessayé ; le message dit s'il faut se reconnecter, activer l'API, ou que quelque chose est introuvable |

## Configurer l'application

Cela se fait une fois à la main dans la [Google Cloud Console](https://console.cloud.google.com) ;
rien dans le dépôt ne le fait.

1. Créer un projet et activer la **Gmail API**, la **Google Calendar API**, la **Google Drive API** et la
   **Google Sheets API**.
2. Configurer l'écran de consentement OAuth (utilisateurs externes) et déclarer les scopes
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
- `gmail.metadata` et `drive.metadata.readonly` sont des scopes restreints : ouvrir l'application à tous demande la vérification de
  Google, avec une évaluation de sécurité chaque année. `gmail.send` et `spreadsheets` sont des scopes
  sensibles : ils demandent la vérification, sans l'évaluation. La console montre la classe de chaque scope déclaré.
