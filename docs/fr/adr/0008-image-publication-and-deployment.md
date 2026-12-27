> **Traduction** de [`adr/0008-image-publication-and-deployment.md`](../../en/adr/0008-image-publication-and-deployment.md). En cas d'écart, la version anglaise fait foi.

# ADR 0008 : Publication des images et déploiement

- **Statut** : Proposé, accepté quand le groupe approuve la pull request qui l'ajoute
- **Date** : 2026-12-14
- **Décideurs** : le groupe
- **Jalon** : MVP
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Le produit doit pouvoir être déployé de façon reproductible, et le contrat de code (section 5) demande
que chaque image soit construite une fois par commit, publiée avec le SHA du commit comme tag, et jamais
construite sur la machine qui la fait tourner. Le dépôt est public et GitHub Actions y est disponible.
La cible est un VPS, partagé avec un autre projet, atteint par SSH, où Docker et Compose sont installés.
Le staging et la production y tournent tous les deux.

## Options considérées

**Où les images sont construites et stockées**

1. **Construire sur le VPS** à partir d'un clone. Pas de registre, mais chaque déploiement compile sur la
   machine de production, et le staging et la production peuvent faire tourner des binaires différents
   pour le même commit.
2. **GHCR**, alimenté par GitHub Actions. Le jeton du workflow suffit pour publier, et aucun autre compte
   ni secret n'est nécessaire. L'hôte a besoin d'un jeton en lecture seule pour tirer les paquets privés.
3. **Docker Hub**. Fonctionne, mais ajoute un compte et un secret de longue durée au dépôt, et limite les
   pulls anonymes.

**Comment l'hôte est mis à jour**

1. **Un script via SSH** qui lance `docker compose pull` et `up` avec un SHA de commit donné.
2. **Un observateur sur l'hôte** (Watchtower) qui suit un tag mobile. Déploie sans exécution de workflow,
   a besoin du socket Docker, et rien n'indique quel commit tourne ni s'il a démarré.
3. **Kubernetes**. Étudié pour le produit final (SYS-K8S), pas pour faire tourner un seul hôte pour le MVP.

## Décision

- **GHCR**, une image par service (`area-gateway`, `area-identity`, `area-connector`,
  `area-workflow`, `area-engine`, `area-web`), paquets privés.
- [`images.yml`](../../../.github/workflows/images.yml) les construit à chaque push sur `main` et les tague
  avec le SHA complet du commit. Un tag `vX.Y.Z` ajoute seulement son nom à l'image du commit taggé, et
  échoue si `main` n'en a jamais publié.
- Chaque image est **analysée avec Trivy**, sur la pull request puis de nouveau avant d'être poussée ; un
  constat `HIGH` ou `CRITICAL` bloque. L'analyseur est épinglé par digest et lit une archive, sans le
  socket Docker (Trivy a été la cible d'une attaque sur la chaîne d'approvisionnement en mars 2026,
  CVE-2026-33634).
- Le déploiement est **un script via SSH** ([`deploy.sh`](../../../deploy/ssh/deploy.sh)) qui démarre les
  images d'un SHA de commit, avec les fichiers Compose de ce commit : staging sur `main`, production sur
  un tag `vX.Y.Z` (#101, #105). Une version qui ne répond pas est remplacée par la précédente (#388), et
  toute version plus ancienne peut être redéployée depuis l'onglet Actions (#389).
- Un tag `vX.Y.Z` déploie en production **sans approbation manuelle** : seul un administrateur peut créer
  un tel tag, ce qui vaut approbation. Une approbation sur l'environnement `production` en ajouterait une
  seconde, y compris pour un retour en arrière, quand le temps compte.
- [`compose.prod.yaml`](../../../compose.prod.yaml) s'applique **par-dessus** `compose.yaml`, pour qu'un
  nouveau service ou une nouvelle variable ne soit décrit qu'une fois. L'hôte a déjà un Traefik qui
  termine le TLS : le produit ne publie aucun port, et seul son propre proxy rejoint le réseau partagé.
  Ce proxy atteint la gateway et le client web par des noms propres à son environnement, parce qu'un autre
  produit de l'hôte peut avoir une `gateway` ou un `web` sur le même réseau.

## Conséquences

- Le staging et la production font tourner les mêmes octets.
- Une vulnérabilité publiée après un merge peut arrêter une publication alors qu'aucun code n'a changé.
  Le correctif est un nouveau commit qui met à jour la dépendance ou l'image de base ; sans correctif
  publié, le constat est accepté dans `.trivyignore` avec sa raison dans
  `docs/en/security/accepted-findings.md`.
- L'APK Android n'est pas l'une de ces images. Le workflow de release le construit, le joint à la GitHub
  Release et le copie dans le volume que sert le client web, sur les deux environnements (#386). Entre deux
  versions publiées, le staging propose donc l'APK de la dernière, pas celui de `main`.
- Le staging et la production sont deux projets Compose avec leurs propres volumes et secrets sur un seul
  hôte : ils ne partagent pas de données, mais ils partagent sa mémoire et son disque.
- L'image web met à niveau ses paquets de base à la construction, parce que l'image de base nginx a du
  retard sur ses propres correctifs. Deux constructions d'un même commit pourraient différer, ce qui est
  la raison pour laquelle un commit n'est construit qu'une fois.
- Un analyseur compare des numéros de version : passer à une autre branche de version peut masquer un
  constat sans le corriger. Vérifier l'avis de l'éditeur avant d'accepter un tel changement.
- Déployer par SHA fait d'un retour arrière la même commande avec un SHA plus ancien. Les migrations de
  base de données ne sont pas annulées par ce retour.
