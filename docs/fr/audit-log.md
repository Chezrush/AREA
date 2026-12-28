# Journal d'audit

_Traduction de [la page anglaise](../en/audit-log.md), qui fait foi._

Le journal en ajout seul des actions du back-office
([ADR 0021](adr/0021-assisted-account-access.md), point 8, [ADR 0027](adr/0027-identity-library.md)) : qui
a fait quoi, à qui, quand et avec quel résultat.

**Ce qui existe aujourd'hui** : le paquet `authkit/audit`, la table `identity.audit_events` et le rôle de
base de données qui peut la purger. **Rien n'y écrit encore** : les méthodes gRPC d'`identity`,
l'enregistrement des routes d'administration et `GET /v1/admin/audit-events` arrivent avec les routes du
back-office (#425, après #423). Rien ne la purge non plus : la durée de conservation est fixée avec le
registre RGPD.

## Une entrée

| Champ | Contenu |
| --- | --- |
| `occurred_at` | Quand, en UTC |
| `actor_id` | Le compte qui a agi. Vide pour la ligne de commande du serveur et pour une connexion échouée |
| `subject_id` | Le compte visé, s'il y en a un |
| `assisted_session_id` | La session assistée, s'il y en a une |
| `operation` | Par exemple `admin.users.disable` |
| `target` | Ce qui est visé quand ce n'est pas un compte, par exemple `service:discord` |
| `outcome` | `succeeded`, `denied` ou `failed` |
| `request_id` | Le `X-Request-ID` de la requête |
| `approver_id` | La seconde personne, pour une action grave |
| `reason` | Saisi par l'auteur de l'action, 1 000 caractères au plus |

Aucun corps de requête ou de réponse n'est stocké, et aucune colonne ne contient de mot de passe, de
jeton ou de second facteur : deux tests échouent quand un champ ou une colonne est ajouté. `operation`,
`target` et `request_id` n'acceptent ni espace ni `@`. `reason` est un texte libre : rien ne peut vérifier
que personne n'y a tapé un secret.

Aucune clé étrangère ne relie une entrée à un compte : elle s'écrit même quand l'action a échoué sur un
compte inconnu, et aucune cascade ne la supprime ni ne la modifie.

## En ajout seul

Un trigger de la base refuse `UPDATE` et `TRUNCATE` à tout le monde, et `DELETE` à tous les rôles sauf
`identity_retention`. Ce rôle ne peut pas se connecter. `deploy/compose/db-init.sh` le crée à chaque
démarrage : une base existante le reçoit avant que la migration passe. `identity` en est membre sans
hériter de ses droits : une purge doit prendre le rôle volontairement, dans sa transaction :

```sql
SET LOCAL ROLE identity_retention;
DELETE FROM audit_events WHERE subject_id = $1;
```

**Limite** : `identity` est propriétaire de la table, puisqu'il passe les migrations. Le trigger protège
le journal contre les requêtes de l'application, y compris une requête fautive, pas contre quelqu'un qui
détient les identifiants d'`identity` et supprime le trigger ou prend le rôle de conservation. Un
superutilisateur PostgreSQL peut aussi désactiver les triggers ou prendre ce rôle. Restaurer une
[sauvegarde](backups.md) plus ancienne remplace toute la base : les entrées écrites après cette copie ne
sont plus dans le journal.

## Lecture

`audit.Log` propose trois opérations. Il ne vérifie pas qui appelle : l'appelant demande d'abord
`audit.read` à `authkit/access`.

- `Record` écrit une entrée. Pour l'écrire dans la transaction du changement qu'elle rapporte,
  `postgres.AppendAuditTx` fait de même : l'entrée n'existe que si le changement est validé.
- `List` renvoie les entrées les plus récentes d'abord, par pages de 20 (100 au plus) avec un curseur. Les
  filtres se cumulent : auteur, compte visé, session assistée, opération, cible et période. Sans début, la
  période couvre les 30 jours précédant sa fin, et le curseur garde ce début pour les pages suivantes. Un
  filtre ou un curseur mal formé est refusé.
- `Export` écrit les mêmes entrées en CSV, 500 à la fois. Il enregistre d'abord l'opération
  `audit.export`, n'écrit rien si cela échoue, et laisse sa propre entrée hors du fichier. Son `succeeded`
  signifie que l'export a été autorisé et a commencé, pas que le fichier entier a été livré. Un `'` est
  placé devant ce qu'un tableur exécuterait comme une formule : `=`, `+`, `-` ou `@` au début d'une valeur,
  ou après un `;`, une tabulation ou un retour à la ligne, même derrière des espaces ou des guillemets.

## Essayer

```sh
make -C authkit test
```

`TestAuditEventsIsAppendOnly` passe les migrations avec le rôle `identity` et montre chaque refus. Sur
une pile lancée, le même refus se montre avec `psql`, dès qu'une entrée existe :

```sql
UPDATE identity.audit_events SET reason = 'x';  -- ERROR: audit_events is append-only: UPDATE refused
```
