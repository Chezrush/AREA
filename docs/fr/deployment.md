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
   `CONNECTOR_TOKEN_KEY`, les jetons tiers stockés ne peuvent pas être lus, et un nouveau `POSTGRES_PASSWORD`
   n'ouvre pas la base existante.
6. **Fournisseurs** : mettre les identifiants et secrets clients dans `env/connector.env`, avec les noms de
   [`server/cmd/connector/.env.example`](../../server/cmd/connector/.env.example), et déclarer
   `https://<host name>/api/v1/oauth/callback` comme URI de redirection chez chaque fournisseur. Les autres
   variables facultatives d'un service vont dans `env/<service>.env`.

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
  `GATEWAY_REGISTER_IP_LIMIT` (et `GATEWAY_CONFIRM_IP_LIMIT`) dans `env/gateway.env` si besoin.
- `AREA_PROXY_HOPS=3` sans ce changement sur l'hôte met tout le monde dans le même compteur : l'en-tête
  contient alors moins d'adresses que prévu, et la gateway compte l'adresse de `edge`.
- Les adresses IPv6 sont comptées par /64, et un /48 en contient 65 536.
- Un autre conteneur sur le réseau partagé `proxy` peut joindre `edge` et forger `X-Forwarded-For`.

## Déployer

Depuis un clone qui contient le commit, une fois son run `images` au vert :

```sh
DEPLOY_HOST=<VPS address> deploy/ssh/deploy.sh staging "$(git rev-parse origin/main)"
```

Le script envoie les fichiers Compose de ce commit, tire les images, démarre la pile et attend
les health checks et `/api/health`, qu'il interroge jusqu'à cinq fois, à 3 s d'intervalle. Sinon, il se termine
en erreur. Quand le pull échoue, la
version en cours et ses fichiers restent tels quels. Le lancer deux fois avec le même commit ne change
rien. Un seul déploiement à la fois par environnement.

Le vérifier de l'extérieur : `curl https://<host name>/api/health` répond `200`.

**Revenir en arrière** en déployant un commit plus ancien. Les migrations de la base ne sont pas annulées.

Sur l'hôte, `release.env` nomme le dernier commit démarré, et les commandes Compose ont besoin des deux
fichiers d'environnement :

```sh
cd /opt/area/staging
docker compose -p area-staging --env-file .env --env-file release.env \
  -f compose.yaml -f compose.prod.yaml ps
```

## Limites

- Aucun workflow ni script ne déploie l'APK Android : `deploy.sh` laisse tel quel le volume `apk` que `web`
  sert sur `/download/area.apk`, et nginx répond 404 tant que ce volume est vide.
- Rien ne sauvegarde la base de données.
- Le Traefik de l'hôte peut journaliser le callback OAuth avec son code dans la query. Le proxy du
  produit, lui, ne le fait pas.
- Il n'y a pas encore de déploiement automatique (#105).
