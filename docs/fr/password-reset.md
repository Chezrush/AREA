# Mot de passe oublié

_Traduction de [la page anglaise](../en/password-reset.md), qui fait foi._

Un lien envoyé par e-mail remplace un mot de passe oublié (#516) : la bibliothèque (`authkit/password`),
les appels d'`identity` et deux routes publiques.

## Parcours

1. `POST /api/v1/auth/password-resets` avec `email` répond toujours `202`, sans corps. `identity` cherche
   le compte **après** avoir répondu : ni la réponse ni sa durée ne disent s'il existe.
2. Un compte confirmé reçoit un e-mail, en anglais ou en français selon `Accept-Language`, avec un lien vers
   `IDENTITY_PASSWORD_RESET_URL#token=…`. Dans le fragment, le jeton n'atteint aucun serveur HTTP ni son journal.
3. `POST /api/v1/auth/password-resets/confirm` avec `token` et `password` (12 à 128 caractères) répond
   `204`. Aucune session n'est ouverte : on se connecte avec le nouveau mot de passe.
4. Un second e-mail annonce que le mot de passe a été modifié.

| Réponse de la confirmation | Sens |
| --- | --- |
| `422 auth.invalid_reset_token` | Jeton inconnu, expiré, remplacé par une demande plus récente ou déjà utilisé |
| `422 request.validation_failed` sur `/password` | Nouveau mot de passe trop court ou trop long ; le lien reste utilisable |
| `429 auth.rate_limited` | Trop d'utilisations de liens depuis cette adresse |

## Dans les clients

| Client | Pages |
| --- | --- |
| Web | Le lien « Mot de passe oublié ? » de la connexion, `/forgot-password`, `/reset-password` (où ouvre le lien de l'e-mail) et, au-delà de la limite de connexion, un décompte avec la voie vers un nouveau mot de passe |
| Mobile | Le même lien et les mêmes écrans. Le lien de l'e-mail ouvre la page web : dans l'application, on colle le lien dans l'écran du nouveau mot de passe (aucun App Link n'est encore configuré) |

## Ce qu'une réinitialisation fait, et ne fait pas

- En une transaction : le nouveau mot de passe (argon2id), et la suppression de toutes les sessions, des défis
  de connexion, des cérémonies de passkey en attente et de l'enrôlement TOTP non confirmé du compte.
- **Le second facteur reste.** L'application d'authentification, les passkeys, les codes de secours et les
  rôles de plateforme ne sont pas touchés : la connexion suivante demande la seconde étape. Lire une boîte
  mail ne suffit pas pour entrer dans un compte protégé.
- **Un compte du personnel sans TOTP confirmé ne reçoit aucun lien**, même avec une passkey : la connexion
  suivante enverrait le code d'enrôlement à la même boîte mail, qu'il suffirait alors de lire pour prendre
  le compte. La demande répond quand même `202`, et un lien émis avant l'attribution du rôle est refusé.
  Pour débloquer la personne, un administrateur retire le rôle, elle réinitialise son mot de passe, puis
  l'administrateur redonne le rôle et l'enrôlement a lieu à la connexion suivante.
- Une réinitialisation supprime aussi les défis d'enrôlement du compte.
- Une connexion qui a vérifié l'ancien mot de passe pendant la réinitialisation n'y survit pas.
- Un compte jamais confirmé ne reçoit aucun lien : il faut réinscrire l'adresse.
- Les échecs de connexion comptés pour l'adresse e-mail, toutes provenances confondues et depuis l'adresse
  qui confirme, sont effacés. Un utilisateur bloqué par la limite de connexion récupère donc son compte tout de
  suite. Ceux comptés pour un autre couple adresse IP et e-mail, et par adresse IP, finissent avec leur
  fenêtre. Les limites sur les défis de connexion et la seconde étape ne sont **pas** effacées.

## Jetons et limites

- 32 octets aléatoires ; la table `identity.password_resets` ne garde que l'empreinte SHA-256, une ligne par
  compte. Une nouvelle demande remplace le lien précédent. Un lien sert une fois, pendant
  `IDENTITY_PASSWORD_RESET_TTL` (1 heure).

| Limite | Par défaut | Réglages |
| --- | --- | --- |
| Demandes par adresse e-mail | 5 par heure | `GATEWAY_PASSWORD_RESET_ACCOUNT_LIMIT`, `_WINDOW` |
| Demandes par adresse IP | 10 par heure | `GATEWAY_PASSWORD_RESET_IP_LIMIT`, `_WINDOW` |
| Utilisations d'un lien par adresse IP | 10 en 15 minutes | `GATEWAY_PASSWORD_RESET_CONFIRM_IP_LIMIT`, `_WINDOW` |

Au-delà d'une limite, la réponse est `429` avec `Retry-After`. Les demandes sont comptées à part des
connexions. Aucune ligne de journal ne contient le jeton, un mot de passe ou l'adresse e-mail.

## Limites connues

- L'e-mail part en tâche de fond d'`identity`, sans passer par sa file, qui devrait conserver le jeton. Il est
  perdu si le service s'arrête brutalement ou si le serveur SMTP le refuse : l'utilisateur redemande. Au plus
  32 sont préparés à la fois ; au-delà, la demande est abandonnée et journalisée (`password_reset.dropped`).
- Quelqu'un peut épuiser les demandes d'une adresse, ou annuler un lien en attente en en demandant un autre.
- Sans Redis, les limites ne s'appliquent pas.

## Essayer

`make dev`, inscrire et confirmer un compte, puis demander un lien sur <http://localhost:8080/forgot-password>
et ouvrir le message dans Mailpit (<http://localhost:8025>).
