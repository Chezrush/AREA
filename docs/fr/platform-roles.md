# Rôles de la plateforme

_Traduction de [la page anglaise](../en/platform-roles.md), qui fait foi._

Ce que l'équipe d'AREA peut faire sur le produit ([ADR 0027](adr/0027-identity-library.md)). Un
utilisateur du produit n'a aucun rôle de plateforme. Les rôles d'équipe
([ADR 0020](adr/0020-ownership-and-teams.md)) sont un autre type, rangé dans une autre table : le
propriétaire d'une équipe n'est rien sur la plateforme.

**Ce qui existe aujourd'hui** : les types (`authkit/principal`), les règles (`authkit/access`), la
table `identity.staff_roles` et la ligne de commande ci-dessous. Un rôle change la connexion : le compte
n'a de session qu'avec un TOTP confirmé, qu'il enrôle à la connexion ([second facteur](second-factor.md)),
et ses sessions à une étape prennent fin. Seul un compte d'équipe peut avoir une session de back-office
([second facteur](second-factor.md#connexion-au-back-office)). Aucune route ne vérifie encore un rôle : la garde de `gateway` et les routes du back-office viennent avec leurs propres tickets (#423).

## Rôles

Les rôles se cumulent : un compte en a autant qu'il faut.

| Rôle | Qui |
| --- | --- |
| `owner` | Le titulaire. Un au plus. Toutes les permissions |
| `admin` | Toutes les permissions sauf les outils développeur |
| `support`, `ops`, `privacy`, `product`, `read_only` | Les rôles métier |
| `dev` | Les outils développeur seulement, sur des données de développement |

## Matrice des permissions

`owner` a toutes les lignes. Le test `TestMatrix` de `authkit/access` vérifie chaque case.

| Permission | admin | support | ops | privacy | product | read_only | dev |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `overview.read` : vue d'ensemble et incidents | Oui | Oui | Oui | Oui | Oui | Oui | |
| `incidents.manage` : déclarer un incident, mode maintenance | Oui | | Oui | | | | |
| `approvals.decide` : approuver une demande | Oui | | | | | | |
| `accounts.read` : utilisateurs, AREA, exécutions | Oui | Oui | | Oui | | Oui | |
| `accounts.assist` : accès assisté, lecture seule | Oui | Oui | | | | | |
| `accounts.assist_write` : accès assisté avec modifications | Oui | Oui | | | | | |
| `accounts.moderate` : désactiver, fermer des sessions, mettre en pause, relancer | Oui | Oui | | | | | |
| `accounts.erase` : supprimer un compte, exporter ses données | Oui | | | Oui | | | |
| `accounts.reset_second_factor` : réinitialiser le second facteur | Oui | | | | | | |
| `services.configure` : intervalle et quotas | Oui | | Oui | | | | |
| `features.manage` : feature flags, bêta, store | Oui | | | | Oui | | |
| `notifications.send` : notifications | Oui | | | | Oui | | |
| `gdpr.manage` : demandes RGPD et registre | Oui | | | Oui | | | |
| `audit.read` : journal d'audit | Oui | | Oui | Oui | | Oui | |
| `infrastructure.read` : infrastructure | Oui | | Oui | | | Oui | |
| `infrastructure.manage` : modifier l'infrastructure ou la configuration | Oui | | Oui | | | | |
| `staff.manage` : équipe, rôles, liens | Oui | | | | | | |
| `devtools.use` : outils développeur | | | | | | | Oui |

Les lignes suivent la matrice de la maquette du back-office
([ADR 0018](adr/0018-back-office-separate-site.md)), avec ces différences :

- `support` a l'accès assisté avec modifications, sans seconde validation (ADR 0027) ;
- « infrastructure, configuration » est coupé en deux, pour que `read_only` ne puisse rien modifier ;
- la réinitialisation du second facteur et les outils développeur viennent de l'ADR 0027.

## Qui peut agir sur qui

- Le rôle `owner` se fixe et se transfère depuis la ligne de commande du serveur seulement.
- Le titulaire donne et retire tous les autres rôles.
- Un admin ne donne et ne retire que les rôles métier, jamais sur le titulaire ni sur un autre admin.
- Seul le titulaire agit sur le compte d'un titulaire ou d'un admin (désactiver, réinitialiser,
  effacer, accès assisté). Un admin ne le peut pas non plus sur son propre compte.
- Le second facteur du titulaire se réinitialise depuis la ligne de commande du serveur seulement.
- Agir sur le compte d'un autre membre de l'équipe demande `admin`.

La base garde un titulaire au plus (`uq_staff_roles_owner`). Supprimer un compte supprime ses rôles,
celui de titulaire compris.

## Ligne de commande

Elle s'exécute dans le conteneur `identity`, qui a déjà l'URL de la base. Le compte doit exister et
avoir confirmé son adresse.

```sh
docker compose exec identity /service staff set-owner vous@example.org
docker compose exec identity /service staff grant collegue@example.org admin
docker compose exec identity /service staff revoke collegue@example.org admin
docker compose exec identity /service staff transfer-owner collegue@example.org
```

| Commande | Effet |
| --- | --- |
| `set-owner <email>` | Fait du compte le titulaire. Refusé tant qu'un autre compte l'est |
| `transfer-owner <email>` | Déplace `owner` vers le compte, en une instruction. L'ancien titulaire garde ses autres rôles |
| `grant <email> <rôle>` | Donne `admin`, `support`, `ops`, `privacy`, `product`, `read_only` ou `dev` |
| `revoke <email> <rôle>` | Retire l'un de ces rôles |

Chaque commande affiche les rôles que le compte a ensuite, et ce qu'elle a retiré.

Un nouveau rôle met fin aux sessions du compte. **Un premier rôle retire aussi son application
d'authentification, ses codes de secours, ses passkeys et ses connexions en attente** : ils ont pu être
enregistrés avec le seul mot de passe, le compte s'enrôle donc à nouveau, protégé par un code envoyé par
e-mail ([second facteur](second-factor.md)). Cela vaut pour le premier titulaire (`set-owner`,
`transfer-owner`) : lancer la commande, puis se connecter et s'enrôler. Hors développement, le serveur doit
pouvoir envoyer des e-mails.

```
vous@example.org holds: [owner]
removed: the authenticator application, 10 recovery codes, 1 passkeys, 2 sessions
```

Rien ne trace encore ces changements : le journal d'audit est un ticket ultérieur.
