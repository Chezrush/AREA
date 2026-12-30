# Microsoft

Code : `server/internal/connector/providers/microsoft/`. Comptes personnels, professionnels et
scolaires, à travers Microsoft Graph.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `new_email` | action, par interrogation (60 s, 30 s au moins) | aucun | `message_id`, `from`, `from_name`, `subject`, `preview`, `received_at`, `url` |
| `event_starting` | action, par interrogation (60 s, 30 s au moins) | `lead_minutes` (5 à 1440, 15 si vide) | `event_id`, `title`, `start`, `end`, `location`, `url` |
| `send_email` | réaction | `to` (1 à 10 adresses séparées par des virgules), `subject` (255 caractères au plus), `body` (texte, 20 000 caractères au plus) | aucune |
| `create_event` | réaction | `title` (255 caractères au plus), `start` (`2026-12-31T09:00:00+01:00`), `duration_minutes` (1 à 1440, 30 si vide), `time_zone` (UTC si vide) | `event_id`, `url` |
| `save_file` | réaction | `folder` (`AREA/Notes`), `name` (`note.txt`), `content` (100 000 caractères au plus) | `file_id`, `name`, `url` |

`preview` est le début du texte de l'email, 255 caractères au plus. `url` l'ouvre dans Outlook sur le
web. Les dates sont en UTC.

## Détection des nouveaux emails

`connector` suit les changements de la boîte de réception (`GET /me/mailFolders/inbox/messages/delta`,
limité aux messages créés). Le curseur garde le lien que Microsoft Graph donne pour continuer, et la date
de réception de l'email le plus récent vu. Le premier passage démarre le suivi maintenant : les emails
déjà présents ne sont pas rejoués. Un email qui arrive pendant qu'il s'exécute vient au passage suivant.
L'identifiant externe d'un événement est celui du message, sous la forme qui ne change pas quand le message
est déplacé.

Microsoft Graph peut oublier un suivi : il refuse alors le lien du curseur (400, 404, 410, ou le code
`syncStateNotFound`). Il rend aussi au plus 5 000 emails à un suivi qui commence à une date. Dans les deux
cas, un nouveau suivi commence, donc les emails reçus entre-temps sont tout de même signalés. L'ordre à
l'intérieur d'une série de changements n'est pas connu, donc il commence cinq minutes avant l'email le plus
récent vu avant cette série, et jamais avant le début du suivi. Les dates sont précises à la seconde et un
email peut être listé en retard : commencer juste après cet email en perdrait. `engine` écarte les emails
listés deux fois.

Les liens ne sont suivis que vers `https://graph.microsoft.com/v1.0/` : le jeton d'accès part avec eux.

**Limites :**

- Un passage lit deux pages de cinquante emails ; les suivants arrivent aux passages suivants.
- Un email sorti de la boîte de réception par une règle, ou supprimé avant le passage, ne donne aucun
  événement.
- Après un suivi oublié, un email reçu dans la même seconde que le plus récent vu est ignoré.
- Un message déplacé vers la boîte de réception n'est signalé que s'il a été reçu après le début du
  suivi.

## Détection d'un événement qui va commencer

À chaque passage, `connector` lit les événements de l'agenda par défaut entre maintenant et la fin du
délai (`GET /me/calendar/calendarView`), chaque occurrence d'une série à part. Il n'utilise pas de requête
delta : celle-ci garde la période de sa première requête, alors que le délai avance avec l'horloge. Un
événement est signalé une fois, quand il entre dans le délai. Son identifiant externe est une empreinte de
son identifiant et de son début, donc un événement déplacé est signalé de nouveau avant son nouveau début.
Le curseur garde les identifiants externes trouvés par le dernier passage.

Le premier passage ne signale rien ; les événements déjà aussi proches arrivent avec le deuxième.

**Limites :**

- Seul l'agenda par défaut est lu. Les événements d'une journée entière et annulés sont ignorés.
- Un événement qui commence pendant que l'action n'est pas interrogée (service arrêté, connexion à
  autoriser de nouveau) n'est pas signalé en retard.
- Un passage lit au plus 500 événements.
- La création d'un événement n'est pas signalée en elle-même.

## Envoi d'un email

L'email part de la boîte de l'utilisateur connecté, en texte brut, et reste dans les *Éléments envoyés*
(`POST /me/sendMail`). Les adresses sont vérifiées à l'enregistrement du workflow. Une valeur qui vient
d'une référence (`{{ trigger.from }}`) passe la même vérification quand l'étape s'exécute : une donnée
tierce ne peut donc ajouter ni un destinataire au-delà du dixième, ni un nom, ni un en-tête.

**Limites :**

- Microsoft Graph n'a pas de clé d'idempotence pour un email : celui dont la réponse s'est perdue peut
  partir deux fois quand l'étape est réessayée.
- Microsoft accepte l'email (202) avant de le remettre : un refus du serveur du destinataire revient par
  un email dans la boîte de réception, et l'étape reste réussie.

## Création d'un événement

L'événement est créé dans l'agenda par défaut de l'utilisateur connecté (`POST /me/events`). `start` porte
toujours son décalage, donc le paramètre désigne un seul moment ; `time_zone` dit seulement dans quel
fuseau Outlook garde l'événement. Les choix sont les noms que Microsoft documente en plus de ceux de
Windows : une ville absente en a une autre dans le même fuseau.

Microsoft Graph prend une heure locale et un fuseau, sans le décalage. En automne, quand les horloges
reculent, une heure locale arrive deux fois et désignerait deux moments. Un événement qui commence ou finit
dans cette heure est donc envoyé en UTC : son moment est juste, et Outlook le garde en UTC au lieu du
fuseau demandé.

L'événement porte un `transactionId` tiré de la clé d'idempotence de l'étape, dont Microsoft Graph se sert
pour ne pas le créer de nouveau quand la requête est répétée. Si la requête répétée est refusée (409),
`connector` cherche l'événement de cette transaction dans sa période et le rend. Microsoft ne documente
pas sa réponse à une requête répétée : cela n'a été essayé que sur un faux serveur.

## Enregistrement d'un fichier

Le texte est envoyé en une requête (`PUT /me/drive/root:/{folder}/{name}:/content`), bien en dessous des
250 Mo que celle-ci accepte. Le dossier est un chemin depuis la racine du OneDrive.

`..`, un nom qui commence par un point ou `~`, finit par un point ou une espace, ou contient l'un de
`" * : < > ? / \ | # %` est refusé à l'enregistrement du workflow ; une valeur qui vient d'une référence
passe la même vérification quand l'étape s'exécute. `Re: bonjour` ne peut donc pas être le nom d'un fichier.

Quand le nom est pris, OneDrive en donne un autre, publié dans `name` : rien de l'utilisateur n'est écrasé.

**Limites :**

- Une étape réessayée après une réponse perdue peut laisser un deuxième fichier.
- Microsoft ne documente pas ce qui se passe quand le dossier n'existe pas : en utiliser un qui existe.

## Accès

Flux OAuth 2.0 par code d'autorisation avec PKCE (`S256`) et un client secret, envoyé dans le corps de la
demande de jeton. Le point d'accès `common` accepte les comptes personnels et ceux de toute organisation.
`prompt=select_account` laisse l'utilisateur choisir le compte.

| Scope | Pourquoi |
| --- | --- |
| `offline_access` | obtenir un refresh token, pour agir quand l'utilisateur est absent |
| `User.Read` | lire l'identifiant et l'adresse du compte, pour nommer la connexion |
| `Mail.Read` | lire l'expéditeur, l'objet et l'aperçu des nouveaux emails ; `Mail.ReadBasic` ne donne pas l'aperçu |
| `Mail.Send` | envoyer un email au nom de l'utilisateur |
| `Calendars.ReadWrite` | lire les événements qui vont commencer, en créer un ; il comprend `Calendars.Read` |
| `Files.ReadWrite` | enregistrer un fichier ; pour cette requête, Microsoft n'a pas de permission limitée à un dossier choisi |

Ce sont toutes des permissions déléguées : l'application n'agit que pour un utilisateur qui a accepté. Le
produit ne lit jamais le corps entier ni les pièces jointes d'un email.

Chaque rafraîchissement donne un nouveau refresh token, qui remplace le précédent. Une organisation peut
interdire à ses utilisateurs d'accepter une application, ou le réserver à ses administrateurs : la
connexion échoue alors comme un consentement refusé.

## Échecs

| Réponse de Microsoft | Résultat |
| --- | --- |
| 401, ou rafraîchissement refusé avec `invalid_grant` ou `interaction_required` | la connexion doit être autorisée de nouveau |
| 429, ou 503 avec `Retry-After` | réessayé après `Retry-After`, ou après 30 s |
| tout autre 5xx, erreur réseau, réponse illisible | `provider.unavailable`, réessayé |
| 403 (permission manquante, règle de l'organisation) et tout autre statut | `provider.rejected`, non réessayé |

**Limite :** une organisation peut demander plus que la connexion, comme un second facteur ou un appareil
connu (accès conditionnel). Microsoft Graph répond alors 403 `insufficient_claims`, et `connector` ne rejoue
pas la demande qui l'accompagne : l'étape ou le passage échoue (`provider.rejected`) tant que la règle
s'applique au compte.

Outlook accorde à une application 10 000 requêtes par 10 minutes et 4 en même temps pour chaque boîte.

## Déconnexion

Le produit supprime ses jetons et met en pause les workflows qui utilisent le service.

**Limite :** le produit ne demande pas à Microsoft de révoquer l'accès. L'application reste dans la liste de
celles que le compte autorise, où l'utilisateur peut la retirer.

## Configurer l'application

Cela se fait une fois à la main dans le
[centre d'administration Microsoft Entra](https://entra.microsoft.com) ; rien dans le dépôt ne le fait.

1. Sous *App registrations*, enregistrer une application pour *Any Entra ID Tenant + Personal Microsoft
   accounts*. Un autre type ne fonctionne pas pour tout le monde avec le point d'accès `common`.
2. Sous *Authentication*, ajouter la plateforme *Web* avec la valeur de `CONNECTOR_OAUTH_REDIRECT_URL`
   (en local `http://localhost:8080/api/v1/oauth/callback`), et celle de chaque serveur déployé. HTTPS est
   obligatoire sauf pour `localhost`. Les clients web et mobile la partagent : le fournisseur répond
   toujours au serveur.
3. Sous *API permissions*, ajouter les permissions déléguées de Microsoft Graph listées plus haut.
4. Sous *Certificates & secrets*, créer un client secret. Copier sa **valeur** (pas son identifiant) et
   l'*Application (client) ID* dans `MICROSOFT_CLIENT_SECRET` et `MICROSOFT_CLIENT_ID` de
   `server/cmd/connector/.env`. Le secret expire à la date choisie là : prévoir son renouvellement.

Les utilisateurs d'autres organisations peuvent ne pas pouvoir accepter une application dont l'éditeur
n'est pas vérifié.
