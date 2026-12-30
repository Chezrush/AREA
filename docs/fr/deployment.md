> **Traduction** de [`deployment.md`](../en/deployment.md). En cas d'écart, la version anglaise fait foi.

# Déploiement

La préproduction et la production tournent sur un seul VPS, derrière le Traefik dont l'hôte dispose déjà, avec les images
que `main` a publiées ([ADR 0008](adr/0008-image-publication-and-deployment.md)). Chacune est un
projet Compose dans `/opt/area/<environment>`, avec sa propre base de données, ses volumes et ses secrets. Rien n'est
construit sur l'hôte.

L'hôte a besoin de Docker avec Compose 2.24.4 ou plus récent, et d'un Traefik qui écoute sur 80 et 443, lit les
labels Docker, dispose d'un réseau externe `proxy`, d'un point d'entrée `websecure` et d'un résolveur de certificats
`le`. Il doit être en version 3.3 ou plus récente.

## Préparer un environnement, une fois

1. **DNS** : un enregistrement `A` du nom d'hôte vers le VPS. Derrière le proxy Cloudflare, régler le mode TLS
   sur « Full (strict) ».
2. **Resend** : vérifier le domaine d'envoi (enregistrements SPF et DKIM), puis créer une clé d'API avec la
   permission « sending access ».
3. **Répertoire**, sur l'hôte :

   ```sh
   sudo install -d -o deploy -g deploy /opt/area /opt/area/staging /opt/area/production
   ```

4. **Registre** : les paquets sont privés. En tant que `deploy`, `docker login ghcr.io` avec un jeton qui a
   `read:packages` seulement.
5. **Secrets** : copier [`init-env.sh`](../../deploy/ssh/init-env.sh) sur l'hôte, puis le lancer en tant que `deploy`
   dans le répertoire de l'environnement. Il écrit `.env` avec de nouvelles clés et de nouveaux mots de passe, lisible par son propriétaire
   seulement, et n'en remplace jamais un.

   ```sh
   cd /opt/area/staging
   bash ~/init-env.sh <host name> <sender address>
   ```

   Renseigner ensuite `RESEND_API_KEY` dans `.env`. Garder une copie de tout le `.env` hors de l'hôte : sans
   `CONNECTOR_TOKEN_KEY`, les jetons tiers stockés ne peuvent pas être lus, sans `IDENTITY_TOTP_KEY` les
   secrets TOTP non plus, et un nouveau `POSTGRES_PASSWORD` n'ouvre pas la base existante.

   Un environnement installé avant l'existence de `IDENTITY_TOTP_KEY` ne se déploie pas tant qu'elle n'est
   pas ajoutée, une fois :

   ```sh
   printf 'IDENTITY_TOTP_KEY=%s\n' "$(openssl rand -base64 32)" >>.env
   ```
6. **Fournisseurs** : mettre les identifiants et secrets clients dans `env/connector.env`, avec les noms de
   [`server/cmd/connector/.env.example`](../../server/cmd/connector/.env.example), et déclarer
   `https://<host name>/api/v1/oauth/callback` comme URI de redirection chez chaque fournisseur. Les autres
   variables facultatives d'un service vont dans `env/<service>.env`. Dès que l'app mobile connecte des
   services, y mettre dans `CONNECTOR_MOBILE_RETURN_URLS` son seul lien `https` vérifié : n'importe quelle
   app d'un téléphone peut revendiquer la valeur par défaut, `area://services`
   ([pourquoi](architecture/README.md)).

## Adresses des clients

La connexion et l'inscription sont limitées par adresse de client, que la gateway lit dans
`X-Forwarded-For`. Par défaut, elle attend deux proxys, celui de l'hôte et `edge`
(`AREA_PROXY_HOPS=2`), et le proxy de l'hôte ne doit pas faire confiance à l'en-tête de n'importe qui, ce qui est
le comportement par défaut de Traefik. Derrière le proxy Cloudflare, l'adresse vue ainsi est celle d'un
serveur Cloudflare, partagée par de nombreux utilisateurs : lister les plages de Cloudflare dans
`forwardedHeaders.trustedIPs` du point d'entrée `websecure` de l'hôte, puis mettre
`AREA_PROXY_HOPS=3` dans `.env`.

Après le déploiement, vérifier le `client_ip` des lignes `authentication attempt` de la gateway : c'est
l'adresse qui est comptée.

Limites connues :

- Derrière Cloudflare, l'adresse comptée est l'une de celles de Cloudflare tant que le proxy de l'hôte ne fait pas confiance à
  ses plages, si bien que de nombreux utilisateurs partagent une même limite. En attendant, augmenter `GATEWAY_LOGIN_IP_LIMIT` et
  `GATEWAY_REGISTER_IP_LIMIT` (et `GATEWAY_CONFIRM_IP_LIMIT`, `GATEWAY_SECOND_STEP_IP_LIMIT`,
  `GATEWAY_TOTP_CONFIRM_IP_LIMIT`) dans `env/gateway.env` si besoin.
- `AREA_PROXY_HOPS=3` sans ce changement sur l'hôte met tout le monde dans le même compteur : l'en-tête
  contient alors moins d'adresses que prévu, et la gateway compte l'adresse de `edge`.
- Les adresses IPv6 sont comptées par /64, et un /48 en contient 65 536.
- Un autre conteneur sur le réseau partagé `proxy` peut joindre `edge` et forger `X-Forwarded-For`.

## Relier GitHub Actions, une fois

Suivre cet ordre : qui peut pousser un tag `v*`, ou lancer un job d'un environnement qui n'est pas limité à
ses références, peut lire la clé. Appliquer d'abord les deux rulesets de `.github/rulesets/`
([intégration continue](ci.md)), puis créer les environnements avec leurs références, puis ajouter les
secrets. Seul l'administrateur du dépôt le peut.

Les deux environnements GitHub ont « Selected branches and tags » comme politique de déploiement. Un job ne lit que les secrets de son
environnement, et seulement depuis les références indiquées ici :

| Environnement | Se lance depuis | Protégé par |
| --- | --- | --- |
| `staging` | `main` et les tags `v*.*.*` | la protection de `main`, et seul un administrateur peut créer un tag `v*` |
| `production` | `main` et les tags `v*.*.*` | la même |

Chacun contient trois secrets et une variable :

| Nom | Valeur |
| --- | --- |
| `DEPLOY_HOST` (secret) | Adresse de l'hôte. Un secret, pour que les journaux la masquent |
| `DEPLOY_SSH_KEY` (secret) | Clé privée créée pour GitHub Actions seulement (`ssh-keygen -t ed25519`). Sa clé publique est dans `~deploy/.ssh/authorized_keys`, après le mot `restrict` |
| `DEPLOY_KNOWN_HOSTS` (secret) | La ligne `known_hosts` de l'hôte, comparée à l'empreinte lue sur l'hôte lui-même |
| `PUBLIC_URL` (variable) | Adresse du produit, affichée à côté du déploiement |

Le compte `deploy` est dans le groupe `docker`, qui donne le contrôle complet de l'hôte : qui détient la
clé le contrôle. Pour la révoquer, supprimer sa ligne dans `authorized_keys`, puis remplacer le secret.

## Déployer

| Quand | Ce qui est déployé | Par |
| --- | --- | --- |
| Une pull request est fusionnée dans `main` | Son commit, en préproduction, une fois ses six images publiées | [`images.yml`](../../.github/workflows/images.yml) |
| Un tag `vX.Y.Z` est poussé | Les images du commit tagué, en production, une fois la GitHub Release créée, et son APK Android, sur les deux | [`release.yml`](../../.github/workflows/release.yml) |
| Quelqu'un lance `redeploy` | Une version plus ancienne et son APK, sur l'un ou l'autre | [`redeploy.yml`](../../.github/workflows/redeploy.yml) |

Les trois lancent [`deploy.sh`](../../deploy/ssh/deploy.sh). Deux déploiements d'un même environnement ne
tournent jamais ensemble (un APK peut être envoyé pendant l'un d'eux : il ne touche à rien d'autre), et la préproduction ignore un commit qui n'est plus le dernier de `main`.

Le script envoie les fichiers Compose du commit, tire ses images, démarre la pile et attend les health
checks des conteneurs. Il demande ensuite au produit, à travers son propre proxy, la page web,
`/api/about.json` et `/api/health`, jusqu'à cinq fois, à 3 s d'intervalle.

- **Le pull échoue** : la version en cours et ses fichiers restent tels quels.
- **La version ne démarre pas ou ne répond pas** : celle qui tournait avant est redémarrée avec ses
  propres fichiers, et le job échoue avec un message qui nomme les deux commits. La page web et le
  catalogue suffisent à détecter une version cassée, sans `/api/health`.
- **Deux fois le même commit** : rien ne change.

L'APK Android ne suit pas les commits de `main`, seulement les versions publiées.
[`publish-apk.sh`](../../deploy/ssh/publish-apk.sh) envoie celui qui est joint à la GitHub Release dans le
volume `apk`, que `web` sert sur `/download/area.apk` : en production après le déploiement, en préproduction
sans déploiement. Il ne remplace le fichier précédent qu'une fois sa somme de contrôle vérifiée, et rien ne
redémarre. Une version sans APK (`v0.1.0`) laisse le fichier tel quel.

Le vérifier de l'extérieur : `curl https://<host name>/api/health` répond `200`.

Pour déployer sans GitHub Actions, depuis un clone qui contient le commit, quand aucun workflow ne déploie
sur le même environnement :

```sh
DEPLOY_HOST=<VPS address> deploy/ssh/deploy.sh staging "$(git rev-parse origin/main)"
DEPLOY_HOST=<VPS address> deploy/ssh/publish-apk.sh staging area-vX.Y.Z.apk
```

## Revenir en arrière

**Actions > redeploy > Run workflow**, avec le tag de la version et l'environnement, ou :

```sh
gh workflow run redeploy.yml -f tag=vX.Y.Z -f environment=production
```

Un tag qui n'existe pas échoue avant tout déploiement. Le prochain merge dans `main` remplace une version
remise en préproduction, mais son APK reste jusqu'à la prochaine version publiée. L'APK vient après le
déploiement : quand seul l'APK échoue, le job est rouge, son message le dit, et la version tourne.

**Les migrations de la base ne sont jamais annulées**, ni par ce workflow ni par le retour automatique à
la version précédente. Chaque migration doit donc laisser un schéma que la version précédente sait encore
utiliser : ajouter d'abord, et ne supprimer une colonne ou une table que dans une version postérieure à
celle qui a cessé de s'en servir. Quand une migration a abîmé les données,
[restaurer une sauvegarde](backups.md#restaurer).

## Sur l'hôte

`release.env` nomme le commit qui tourne, et `previous/` contient les fichiers qu'un déploiement raté remet
en place. Un fichier nommé `deploying` signifie que le dernier déploiement a été interrompu ou qu'aucune
version n'a répondu. Les commandes
Compose ont besoin des deux fichiers d'environnement :

```sh
cd /opt/area/staging
docker compose -p area-staging --env-file .env --env-file release.env \
  -f compose.yaml -f compose.prod.yaml ps
```

## Limites

- Un nouvel environnement répond 404 sur `/download/area.apk` jusqu'à ce qu'une version publiée, ou
  `redeploy`, lui donne un APK. Quand un déploiement raté remet la version précédente, l'APK ne change pas non
  plus.
- Cloudflare demande aux navigateurs de garder l'APK quatre heures, bien que `web` réponde `no-cache` : qui
  vient de télécharger le précédent peut le recevoir à nouveau.
- Les images des versions précédentes restent sur le disque de l'hôte : les supprimer à la main quand il se
  remplit.
- Une connexion coupée pendant un déploiement peut le laisser à moitié fait : le relancer. S'il échoue, la
  dernière version qui répondait est remise en place.
- Les [sauvegardes](backups.md) de la base de données restent sur le même hôte.
- Le Traefik de l'hôte peut journaliser le callback OAuth avec son code dans la query. Le proxy du
  produit, lui, ne le fait pas.
