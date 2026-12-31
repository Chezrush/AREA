# Sauvegardes

Le service `backup` de [`compose.yaml`](../../compose.yaml) copie la base PostgreSQL à intervalle régulier, en
développement comme sur un serveur. Une seule commande restaure une copie.

| Quoi | Valeur |
| --- | --- |
| Fréquence | Une copie toutes les 6 heures (`BACKUP_INTERVAL_HOURS`), et une au démarrage de la pile s'il n'y a pas de copie récente |
| **Perte de données maximale** | **6 heures**, plus les 5 minutes entre deux vérifications et la durée de la copie |
| Conservation | 14 jours (`BACKUP_RETENTION_DAYS`) ; les anciennes copies ne sont supprimées qu'après la réussite d'une nouvelle |
| Contenu | Toute la base : comptes, connexions, workflows, exécutions et tâches en file |
| Emplacement en développement | Le volume `backups`. `docker compose down --volumes` le supprime avec la base |
| Emplacement sur un serveur | `/opt/area/backups/<environnement>` sur le disque de l'hôte, hors de tout volume |

Une copie est un fichier `pg_dump` nommé d'après son heure UTC, comme `area-20261227T060000Z.dump`. Elle ne
reçoit ce nom qu'une fois que `pg_dump` a réussi et que `pg_restore` lit sa table des matières.

## Restaurer

En développement :

```sh
make backup                                        # copier maintenant
docker compose exec backup sh /backup.sh list      # lister les copies
make restore BACKUP=latest                         # ou le nom d'une copie
```

Sur un serveur, depuis un clone :

```sh
DEPLOY_HOST=<VPS address> deploy/ssh/restore.sh production list
DEPLOY_HOST=<VPS address> deploy/ssh/restore.sh production area-20261227T060000Z.dump
```

[`restore.sh`](../../deploy/compose/restore.sh) lit la table des matières de la copie, arrête les services qui
écrivent, restaure et redémarre la pile, même après un échec. Le produit est indisponible pendant ce temps :
environ 20 secondes avec une base presque vide sur une machine de développement, davantage avec plus de données.

- **La copie remplit une nouvelle base**, qui ne remplace l'actuelle qu'une fois complète. Si elle ne peut pas
  être restaurée, les données ne changent pas et le produit redémarre dessus.
- **Les données remplacées sont d'abord copiées**, sous le nom `replaced-<heure>.dump` : restaurer ce fichier
  pour annuler. `latest` ne désigne jamais l'une de ces copies.
- **Une base abîmée est remplacée quand même.** Si elle ne peut pas être copiée, elle reste sur le serveur sous le
  nom `area_kept_<id>`, que la commande affiche. La supprimer à la main quand elle ne sert plus.
- **Les données restaurées sont copiées à la fin** : `latest` les désigne alors.
- **Les copies continuent après un incident**, et une base vide est copiée dès que la pile démarre sur un volume
  perdu. `latest` peut alors ne plus contenir les données : lister les copies et en nommer une d'avant l'incident.
- **Une copie plus ancienne fonctionne avec la version actuelle** : les migrations s'exécutent au démarrage de la
  pile. Une copie faite par une version *plus récente* que celle qui tourne n'est pas prise en charge.
- **Des réactions peuvent s'exécuter deux fois.** Le produit oublie ce qu'il a fait après la copie : un événement
  détecté depuis peut relancer son workflow, et une tâche en file dans la copie s'exécute à nouveau.
- **Ce qui a été supprimé depuis la copie revient** : comptes, sessions fermées. Supprimer à nouveau ces comptes.
- **Certaines connexions sont à refaire** : un service qui remplace son jeton de rafraîchissement à chaque
  utilisation refuse l'ancien, celui de la copie.

Sur un serveur, une restauration et un déploiement s'attendent ou se refusent. Une restauration fonctionne après un
déploiement qui a échoué, c'est là qu'on en a besoin. Si la connexion SSH est perdue, elle continue : sa sortie est
dans `/opt/area/<environnement>/restore.log`.

## Répéter

La CI le fait à chaque changement du serveur ou du déploiement, dans le job `Start from a fresh clone`
([`fresh-start.sh`](../../.github/scripts/fresh-start.sh)) : elle crée un compte, copie la base, la détruit,
restaure la copie et retrouve le compte. D'autres tests couvrent les copies impossibles à restaurer
([`backup.test.sh`](../../deploy/compose/backup.test.sh)). À la main, sur une pile de développement avec un compte et un workflow :

```sh
make backup
docker compose exec postgres psql -U area -d postgres -c 'DROP DATABASE area WITH (FORCE)'
make restore BACKUP=latest
```

Entre les deux dernières commandes, `/api/health` répond `503`. Ensuite, se connecter : les workflows et leurs
exécutions sont revenus.

## Ce qui protège les copies

- Les jetons OAuth et les secrets des connexions sont chiffrés dans la base, donc dans les copies aussi. La clé,
  `CONNECTOR_TOKEN_KEY`, est dans `.env` et jamais dans une copie. **Garder aussi `.env` ailleurs** : sans la clé,
  un produit restauré fonctionne, mais chaque utilisateur doit reconnecter ses services. Il en va de même
  pour `IDENTITY_TOTP_KEY`, qui chiffre les secrets TOTP ([second facteur](second-factor.md)).
- Les mots de passe sont des empreintes argon2id, et les sessions et les liens de confirmation des condensats.
- **Le reste est lisible** : adresses e-mail, workflows et données des exécutions. Seul l'administrateur de l'hôte
  peut lire les fichiers (mode `600`).
- Un compte supprimé par son utilisateur reste dans les copies jusqu'à la fin de leur conservation.

## Limites

- **Les copies d'un serveur sont sur le même disque que sa base.** Elles couvrent une erreur, une mauvaise
  migration ou la perte d'un volume, pas la perte de l'hôte. Rien ne les envoie encore ailleurs.
- Rien n'alerte quand une sauvegarde échoue. Le journal le dit (`docker compose logs backup`), et le service
  réessaie cinq minutes plus tard.
- **Une version jusqu'à la v0.2.0 n'a pas de service `backup`.** Y revenir arrête les copies et retire la commande
  de restauration ; les fichiers restent dans `/opt/area/backups`.
- `.env` et l'APK Android ne sont pas copiés. Redis ne contient que des caches et des limites de débit.
