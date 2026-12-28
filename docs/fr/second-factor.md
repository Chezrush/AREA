# Second facteur : application d'authentification et codes de secours

La partie bibliothèque du second facteur ([ADR 0027](adr/0027-identity-library.md)).

**Ce qui existe aujourd'hui** : `authkit/secondfactor/totp` et `authkit/secondfactor/recovery`, leurs deux
tables et la clé de chiffrement d'`identity`. **Aucune route ne les appelle encore** : personne ne peut
activer un second facteur, et la connexion n'en demande aucun. Les routes, les e-mails, la
réauthentification et la limite d'essais arrivent avec #500, #501 et #502. Les passkeys sont #505.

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

## Essayer

```sh
make -C authkit test
```

Les tests de `authkit/secondfactor` exécutent les appels ci-dessus sur un vrai PostgreSQL : mauvais code, pas
rejoué, un même code envoyé huit fois en même temps, secret recopié sur un autre compte ou modifié d'un
octet.
