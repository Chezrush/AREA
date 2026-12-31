# Fournisseurs de connexion

> **Traduction** de [`docs/en/providers/sign-in.md`](../../en/providers/sign-in.md). En cas d'écart, la version anglaise fait foi.

Code : `authkit/federation/` et `authkit/providers/{google,microsoft}/`
([ADR 0027](../adr/0027-identity-library.md)). Côté serveur : `server/internal/identity/signin.go`.

**Personne ne peut encore se connecter avec eux** : les parcours restent à écrire (#527 à #530).
Aujourd'hui, `identity` lit les enregistrements, refuse au démarrage celui qui est incomplet ou mal formé et
journalise le nom des fournisseurs configurés.

Ce n'est pas la connexion à un Service : le Service Google de `connector` ([Google](google.md)) a son
propre client et ses propres variables.

## Configuration

Variables de `identity`, dans `server/cmd/identity/.env` :

| Variable | Valeur |
| --- | --- |
| `IDENTITY_GOOGLE_CLIENT_ID`, `IDENTITY_GOOGLE_CLIENT_SECRET` | client OAuth de la console Google Cloud |
| `IDENTITY_MICROSOFT_CLIENT_ID`, `IDENTITY_MICROSOFT_CLIENT_SECRET` | application enregistrée dans Microsoft Entra |
| `IDENTITY_MICROSOFT_TENANT` | `common` (par défaut), `organizations`, `consumers`, ou l'identifiant ou un domaine d'un annuaire |
| `IDENTITY_PROVIDER_TIMEOUT`, `IDENTITY_PROVIDER_MAX_RESPONSE_BYTES` | bornes d'un appel, `5s` et `1048576` |

Un fournisseur sans identifiant ni secret n'est pas proposé. L'un sans l'autre arrête le service.

## Ce qu'un fournisseur déclare

| | Google | Microsoft |
| --- | --- | --- |
| Document de découverte | `https://accounts.google.com/.well-known/openid-configuration` | `https://login.microsoftonline.com/{tenant}/v2.0/.well-known/openid-configuration` |
| `iss` accepté | `https://accounts.google.com` ou `accounts.google.com`, enregistré sous la première forme | `https://login.microsoftonline.com/{tid}/v2.0`, `tid` étant le locataire du jeton |
| Locataire | aucun | `tid` est un identifiant d'annuaire, admis par `IDENTITY_MICROSOFT_TENANT` ; `organizations` refuse les comptes personnels |

Sources : [Google](https://developers.google.com/identity/openid-connect/openid-connect),
[découverte Microsoft](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc),
[émetteur et locataire Microsoft](https://learn.microsoft.com/en-us/entra/identity-platform/access-tokens).

Laissé aux parcours : la demande d'autorisation (`state`, `nonce`, PKCE), l'échange du code, la
signature du jeton d'identité et, pour Microsoft, la propriété `issuer` de la clé de signature.

## Règles

- Un secret est un `federation.Secret` : il s'affiche, se journalise et se sérialise en `[redacted]`.
- Une identité externe est désignée par son émetteur et son `sub`, jamais par son adresse e-mail.
  `federation` et les fournisseurs n'importent ni les comptes ni leur stockage (un test le vérifie) :
  aucun compte n'est rattaché par adresse.
- Les appels passent par `platform/egress` ; `authkit` n'a pas de client HTTP par défaut.
- Les tests utilisent `authkit/federation/federationtest` ou répondent eux-mêmes à la requête : aucun
  n'appelle un fournisseur.

## Ajouter un fournisseur

Un dossier `authkit/providers/<name>/` qui implémente `federation.Provider`, ses variables dans
`signin.go` et dans `server/cmd/identity/.env.example`.
