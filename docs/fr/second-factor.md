# Second facteur : application d'authentification et codes de secours

Le second facteur d'un compte ([ADR 0027](adr/0027-identity-library.md)) : la bibliothèque
(`authkit/secondfactor`), les appels d'`identity` et les routes publiques.

**Ce qui existe aujourd'hui** : un utilisateur connecté peut enrôler une application d'authentification,
obtenir des codes de secours, les remplacer et retirer l'application. **La connexion ne demande encore
aucun second facteur** (#502), et rien n'emploie donc un code de secours par l'API. Aucun écran client
n'existe (#508, #512). L'enrôlement de l'équipe à la connexion est #673, les passkeys #505.

## Routes

Toutes demandent une session. « Récente » veut dire que l'utilisateur a prouvé qui il est sur cette session
il y a moins de 10 minutes, à la connexion ou avec `POST /api/v1/auth/reauthenticate`
(`403 auth.reauthentication_required` sinon).

| Route | Effet | Récente | Erreurs propres |
| --- | --- | --- | --- |
| `GET /api/v1/auth/factors` | TOTP activé et depuis quand, codes de secours restants. Aucun secret | non | |
| `POST /api/v1/auth/factors/totp` | Un nouveau secret et son URI `otpauth://`, cette seule fois | oui | `409 auth.factor_already_enabled` |
| `POST /api/v1/auth/factors/totp/confirm` | `{"code":"123456"}` active le TOTP et rend dix codes de secours, cette seule fois | oui | `401 auth.invalid_second_step`, `409 auth.enrolment_not_started`, `409 auth.factor_already_enabled` |
| `DELETE /api/v1/auth/factors/totp` | Supprime le secret et les codes | oui | `409 auth.factor_not_enabled`, `403 auth.factor_required` (équipe) |
| `POST /api/v1/auth/factors/recovery-codes` | Dix nouveaux codes ; les anciens cessent de marcher | oui | `409 auth.factor_not_enabled` |

- Aucune ne prend d'`Idempotency-Key` : un rejeu ne doit rendre ni secret ni codes stockés. Si la réponse de
  la confirmation est perdue, demander de nouveaux codes.
- Activer et retirer le TOTP envoient un e-mail dans la langue du compte, par
  l'[outbox](architecture/README.md) : l'événement est écrit dans la transaction du changement.
- Les lignes de journal `totp.enabled`, `totp.disabled` et `recovery_codes.regenerated` nomment
  l'utilisateur, jamais un secret ni un code.
- **Aucune limite d'essais pour l'instant** (#504). La confirmation demande une réauthentification récente :
  une session volée ne suffit donc pas pour essayer des codes sur un enrôlement en attente ; une session
  ouverte depuis moins de 10 minutes le peut encore, sans borne. Un enrôlement en attente n'expire pas.

## Essayer

La pile lancée (`make dev`), avec `$TOKEN` issu d'une connexion `"session":"bearer"` de moins de dix
minutes :

```sh
curl -i -X POST http://localhost:8080/api/v1/auth/factors/totp -H "Authorization: Bearer $TOKEN"
# ajouter `secret` à une application d'authentification, puis donner son code
curl -i http://localhost:8080/api/v1/auth/factors/totp/confirm -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"code":"123456"}'
curl -i http://localhost:8080/api/v1/auth/factors -H "Authorization: Bearer $TOKEN"
```

L'e-mail arrive dans Mailpit, le serveur de courrier de développement de la pile.

## Ce que fait la bibliothèque

| Appel | Effet |
| --- | --- |
| `totp.Start` | Un nouveau secret, en attente, à la place de celui en attente. Rend l'URI `otpauth://` et le secret en base32, cette seule fois |
| `totp.Confirm` | Un code de l'application active le TOTP et rend dix codes de secours, cette seule fois |
| `totp.Status` | Activé, et depuis quand |
| `totp.Verify` | Vérifie le code d'une connexion |
| `totp.Disable` | Supprime le secret et les codes de secours. Refusé à un membre de l'équipe |
| `totp.Reopen` | Pour l'équipe seulement : consomme un code de secours et recommence l'enrôlement ; l'ancien secret cesse de marcher aussitôt |
| `recovery.Use` | Un code de secours comme seconde étape. Refusé à un membre de l'équipe, qui n'a que `totp.Reopen` |
| `recovery.Regenerate` | Un nouveau jeu de dix codes ; l'ancien cesse de marcher |
| `recovery.Remaining` | Le nombre de codes restants |

## Règles

- **Codes de l'application** : RFC 6238 avec SHA-1, 6 chiffres et des pas de 30 s, calculés par
  [`pquerna/otp`](https://github.com/pquerna/otp). Un pas avant et après le pas courant est accepté, pour un
  téléphone dont l'horloge diffère.
- **Un pas de temps sert une fois** : une fois un code accepté, le même et tout code plus ancien sont
  refusés. C'est la base qui compare les pas : deux requêtes avec le même code ne peuvent pas passer toutes
  les deux.
- **Codes de secours** : 80 bits aléatoires, affichés `XXXX-XXXX-XXXX-XXXX` en base32. La casse, les espaces
  et les tirets ne comptent pas à la saisie. Seul le condensat SHA-256 est stocké. Chacun sert une fois.
- **Un code de secours n'est consommé que si la session s'ouvre** : `recovery.Use` donne à la fonction qui
  ouvre la session sa propre transaction (`session.Sessions.In`) : la session et le code consommé sont
  validés ensemble, ou pas du tout.
- **Équipe** : le TOTP est obligatoire, il ne peut donc pas être retiré. Un code de secours ne fait que
  rouvrir son enrôlement.

## Secrets au repos

Un secret TOTP est chiffré par `identity` avec l'enveloppe de la plateforme (AES-256-GCM, une clé de données
par valeur) avant d'être stocké dans `totp_credentials`, avec la donnée additionnelle
`identity/totp/<user_id>` : un secret chiffré recopié sur un autre compte ne s'ouvre pas. L'identifiant de la
clé est stocké à côté.

La clé est `IDENTITY_TOTP_KEY`, 32 octets en base64 (`openssl rand -base64 32`). `identity` ne démarre pas
sans elle, et refuse hors développement la clé publique de `.env.example`. La garder à part de la base :
sans elle, chaque utilisateur enrôlé doit employer un code de secours et s'enrôler de nouveau. Aucun outil
ne change encore la clé.

## Vérifier

```sh
make -C authkit test
make -C server test
```

Les tests de `authkit/secondfactor` exécutent les appels ci-dessus sur un vrai PostgreSQL : mauvais code, pas
rejoué, un même code envoyé huit fois en même temps, secret recopié sur un autre compte ou modifié d'un
octet. Ceux de `server/internal/identity/app` enrôlent, confirment et retirent par `identity`, avec les
événements, et le test de conformité du gateway couvre chaque route et chaque erreur.
