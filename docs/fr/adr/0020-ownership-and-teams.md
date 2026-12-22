> **Traduction** de [`adr/0020-ownership-and-teams.md`](../../en/adr/0020-ownership-and-teams.md). En cas d'écart, la version anglaise fait foi.

# ADR 0020 : Propriété des AREA, et équipes

- **Statut** : Accepté
- **Date** : 2026-12-21
- **Décideurs** : le groupe
- **Jalon** : après le MVP (le code des équipes vient plus tard ; le modèle de propriété est décidé maintenant)
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Aujourd'hui, chaque ligne qui appartient à quelqu'un nomme un utilisateur, sans clé étrangère, car les
comptes vivent dans le schéma `identity` (contrat de code, section 1.4). Lu dans les migrations et les requêtes sqlc :

| Schéma | Table | Propriétaire aujourd'hui | A besoin d'un propriétaire ? |
|---|---|---|---|
| `workflow` | `workflows` | `user_id` | Oui |
| `workflow` | `workflow_versions` | via `workflow_id` (FK, cascade) | Non, hérite |
| `workflow` | `idempotency_keys` | `user_id`, unique `(user_id, key)` | Non : la clé appartient à l'appelant qui l'a envoyée |
| `connector` | `connections` | `user_id`, unique `(user_id, provider_id)` | Oui |
| `connector` | `connection_tokens` | via `connection_id` (FK, cascade) | Non, hérite |
| `connector` | `oauth_states` | `user_id`, vérifié par `ConsumeOAuthState` | Oui, et garde `user_id` (qui a lancé le parcours) |
| `connector` | `executions` | `user_id`, vérifié par `ClaimExecution` | Oui |
| `engine` | `hooks` | `user_id`, copié depuis `SetHook` | Oui |
| `engine` | `hook_events`, `run_steps` | via `hook_id`, `run_id` (FK) | Non, héritent |
| `engine` | `runs` | `user_id`, index `(user_id, created_at, id)` | Oui |
| `identity` | `users`, `sessions`, `email_confirmations` | sont l'utilisateur | Non |

Sept tables dans trois schémas portent `user_id`, lues ou écrites par 25 requêtes sqlc (9 dans `workflow`,
8 dans `connector`, 8 dans `engine`). Deux triggers comptent : `trg_runs_refuse_finished_change` refuse tout
`UPDATE` ou `DELETE` d'un run dans un état terminal (contrat, section 9), et
`trg_workflow_versions_refuse_change` refuse tout `UPDATE` d'une version.

`gateway` signe un jeton Ed25519 de 60 secondes dont la seule information sur l'appelant est `sub`, l'utilisateur
(`server/internal/platform/authtoken`). Les services le lisent avec `authtoken.User`. Les appels en arrière-plan
(`Poll`, `Execute`, `Subscribe`, `Unsubscribe`, `GetVersion`, `SetHook`) ne portent pas de jeton et prennent un
champ `user_id` affirmé par le service appelant ([ADR 0017](0017-service-identity-and-webhooks.md)).
Des limites de débit n'existent que sur les endpoints d'authentification (clés par IP, compte et e-mail, dans
Redis) ; il n'y a pas de quota par utilisateur.

La passation du design (`design/design-system/passation/README.md` et les planches « 10. Web, équipes »)
demande des équipes à la manière des organisations de Better Auth, avec quatre rôles, des connexions partagées
dont les jetons ne sont jamais montrés, et des invitations valables 7 jours (marqué « à trancher »). Elle dit
aussi que les AREA personnels d'un membre restent invisibles pour l'équipe.

## Pourquoi cette décision mérite un ADR

La propriété est une colonne dans sept tables et un champ dans six messages gRPC. La choisir quand il y aura
plus de code et plus d'historique de runs veut dire un rattrapage plus gros face à un trigger d'immuabilité.
Décider le modèle maintenant permet aux prochaines migrations d'ajouter les bonnes colonnes une seule fois.

## Options considérées

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **A. Propriété par utilisateur seulement** (aujourd'hui) | Aucun travail maintenant | Les équipes sont dans le design. Les ajouter plus tard touche les mêmes 7 tables et 25 requêtes, plus un rattrapage de chaque run terminé, qui exige de désactiver le trigger des runs ; plus on attend, plus de runs et de code supposent `user_id` |
| **B. Partager les AREA par lien, sans équipes** | Pas de modèle d'appartenance | Pas de rôles, donc pas de lecteur ; une connexion partagée agirait pour quiconque détient le lien ; retirer un accès oblige à changer les liens |
| **C. Un schéma ou une base par équipe** | Isolation forte | Les migrations tournent par locataire via `<service> migrate` ; l'espace personnel d'un utilisateur et ses équipes sont dans des bases différentes, donc « mes AREA » devient une requête éclatée ; rien dans notre charge ne le demande |
| **D. Un service d'organisations externe, ou la bibliothèque Better Auth** | Invitations et rôles prêts à l'emploi | L'authentification reste codée par l'équipe (décision du 2026-12-08, [ADR 0024](0024-authentication-built-by-the-team.md)) ; Better Auth est une bibliothèque TypeScript et notre serveur est en Go (ADR 0001), il faudrait donc un service Node qui détient des données d'identité à côté d'`identity` |
| **E. Propriétaire = utilisateur ou équipe, modèle d'organisation codé dans `identity`** | Une paire de colonnes par table ; conforme au design ; pas de nouveau service | Contrôles d'appartenance à construire ; une suppression d'équipe doit atteindre trois schémas sans clés étrangères |

## Décision

**E.** Chaque AREA (workflow), chaque connexion à un service et chaque run appartient à un **propriétaire** :
un utilisateur ou une équipe. On reprend le modèle de données des organisations de Better Auth, sans la bibliothèque.

**Entités, dans le schéma `identity`.** `organisations` (nom, slug) ; `organisation_members`
(organisation, utilisateur) ; `teams` (organisation, nom) ; `team_members` (équipe, utilisateur, `role`) ;
`invitations` (organisation, équipe, e-mail, rôle, auteur de l'invitation, `expires_at`, statut). Le rôle est porté
par l'appartenance à l'équipe, comme le dit le design (« Les rôles sont ceux de l'équipe »). Chaque équipe a
exactement un propriétaire. Tant que le produit n'a pas besoin de plusieurs équipes par organisation, créer
une équipe crée son organisation, et les clients ne montrent que l'équipe.

**Rôles et permissions** (d'après la planche de design « Rôles et permissions ») :

| Permission | Propriétaire | Administrateur | Membre | Lecteur |
|---|---|---|---|---|
| Voir les AREA, les runs et les connexions de l'équipe (jamais les jetons) | Oui | Oui | Oui | Oui |
| Créer, modifier, activer, désactiver ses AREA | Oui | Oui | Oui | Non |
| Supprimer un AREA créé par un autre membre | Oui | Oui | Non | Non |
| Utiliser une connexion partagée dans un AREA | Oui | Oui | Oui | Non |
| Ajouter, reconnecter ou retirer une connexion | Oui | Oui | Non | Non |
| Inviter et retirer des membres, changer les rôles, renommer l'équipe | Oui | Oui | Non | Non |
| Transférer la propriété, supprimer l'équipe | Oui | Non | Non | Non |

**Colonnes.** `workflows`, `connections`, `oauth_states`, `executions`, `hooks` et `runs` reçoivent
`owner_type text NOT NULL CHECK (owner_type IN ('user', 'team'))` et `owner_id uuid NOT NULL`, sans
clé étrangère. `workflows` reçoit `created_by uuid` (nullable) pour la règle « supprimer l'AREA d'un autre
membre ». Les clés uniques et de liste passent au propriétaire : `uq_connections_owner_type_owner_id_provider_id`,
`idx_workflows_owner_type_owner_id_created_at_id`, `idx_runs_owner_type_owner_id_created_at_id`.
`idempotency_keys` garde `user_id`, et le propriétaire entre dans l'empreinte de sa requête.

**Qui peut agir pour un propriétaire.** Pour une requête, `gateway` demande à `identity` le rôle de l'appelant sur le
propriétaire nommé par la requête et le signe dans le jeton interne, à côté de `sub` (claims `own` et
`role`). Les services vérifient le rôle dans le jeton et filtrent par propriétaire. Un utilisateur qui n'est pas membre reçoit
`404` comme aujourd'hui ; un membre dont le rôle est insuffisant reçoit `403` avec un nouveau code `auth.forbidden`.
Les appels en arrière-plan remplacent `user_id` par le propriétaire (`owner_type`, `owner_id`) : le hook et le run le portent,
donc un run ne dépend jamais du membre qui a créé l'AREA. `connector` n'utilise une connexion que si
son propriétaire est celui de l'appel : un AREA d'équipe n'utilise jamais la connexion personnelle d'un membre, et
inversement.

| Option | Fraîcheur | Coût | Verdict |
|---|---|---|---|
| Chaque service appelle `identity` avec un cache court | Durée du cache | Un appel ou un cache dans trois services ; `identity` sur chaque chemin chaud | Écartée |
| Le jeton liste toutes les équipes et tous les rôles de l'utilisateur | Durée du jeton (60 s) | Le jeton grossit avec les équipes ; la liste fuit vers chaque service | Écartée |
| **`gateway` signe le rôle pour le seul propriétaire de l'appel** | Relu à chaque requête | Un appel à `identity` par requête d'équipe, dans `gateway`, qui appelle déjà `ValidateSession` à chaque fois | **Retenue** ; conforme à la section 17 du contrat |

**Intégrité sans clés étrangères.** Un propriétaire est valide parce qu'`identity` s'en est porté garant quand la ligne a été
écrite : aucun service n'accepte un propriétaire absent de son jeton. Supprimer une équipe ou un utilisateur est une
suppression définitive (contrat, section 9, RGPD) : `identity` supprime ses lignes, puis une tâche de la file de travail demande à `workflow`,
`connector` et `engine` de tout supprimer pour ce propriétaire, relancée jusqu'à confirmation des trois
(idempotente, contrat, section 18). `connector` révoque les jetons chez le fournisseur quand c'est possible.
Les runs terminés sont refusés par le trigger, ils sont donc purgés par le rôle de rétention nommé en
section 9, qui n'existe pas encore. Le délai de 30 jours dessiné par le design est « à trancher ». Un utilisateur qui
possède une équipe ne peut pas supprimer son compte avant de la transférer ou de la supprimer ; ses valeurs `created_by`
deviennent `NULL`.

**Transfert.** Transférer la propriété d'une équipe ne change que `team_members` (le design demande au nouveau propriétaire
d'accepter sous 7 jours). Déplacer un AREA vers un autre propriétaire met à jour `workflows` et, via `SetHook`,
`hooks`, et enregistre une nouvelle version dont les connexions appartiennent au nouveau propriétaire. Les runs gardent le propriétaire qu'ils
avaient à leur création : les runs terminés ne peuvent pas changer, et les anciens runs personnels peuvent contenir des données personnelles.

**Connexions partagées et `needs_reauth`.** Une connexion d'équipe est listée à tous les membres avec son
statut, son libellé et qui l'a connectée, jamais ses jetons. Quand elle passe en `needs_reauth`, chaque AREA d'équipe
qui l'utilise voit ses étapes échouer avec `connection.needs_reauth` ; seuls un propriétaire ou un administrateur peuvent la reconnecter.

## Conséquences

**Positives**

- Une paire de colonnes de propriétaire par table, sans jointure ni clé étrangère entre schémas ; runs et hooks continuent de fonctionner quand le membre qui a construit un AREA s'en va.

**Négatives et coûts acceptés**

- Le rattrapage de `runs` exige de désactiver le trigger dans la migration ; sa migration down aussi.
- Une connexion partagée consomme un seul quota fournisseur pour toute l'équipe.
- `gateway` fait un appel de plus à `identity` par requête d'équipe.

**Plan de migration avec goose** (chaque fichier a un up et un down ; une migration fusionnée n'est jamais modifiée) :

1. `identity` : créer les cinq tables (ajout seul).
2. `connector`, `workflow`, `engine`, dans n'importe quel ordre : ajouter `owner_type` (défaut `'user'`) et un
   `owner_id` nullable ; dans un second fichier, rattraper `owner_id = user_id`, en désactivant le trigger des runs pour `runs` seulement.
3. Déployer le code qui écrit à la fois `user_id` et le propriétaire, et lit le propriétaire ; ajouter les champs de propriétaire aux
   messages gRPC (`buf breaking` accepte les champs ajoutés).
4. Contraindre : `owner_id NOT NULL`, remplacer les clés uniques et les index, retirer le défaut.
5. Ouvrir les endpoints d'équipe ; plus tard, supprimer `user_id` là où le propriétaire le remplace et réserver les champs proto.

**OpenAPI** : nouveaux chemins `/v1/teams` (membres, invitations, rôles, transfert) ; `owner` sur les workflows,
les connexions et les runs ; les opérations de liste et de création prennent un `owner` facultatif, son absence désignant
l'espace personnel de l'appelant, donc les clients actuels continuent de fonctionner ; `403 auth.forbidden` documenté.

## ADR liés

- [ADR 0003](0003-modele-moteur-workflows.md) (modèle de workflow) et [ADR 0004](0004-persistance-postgresql.md) (PostgreSQL, un schéma par service).
- [ADR 0011](0011-architecture-microservices-grpc.md) : les services et la confiance entre eux.
- [ADR 0017](0017-service-identity-and-webhooks.md) : identité des appels en arrière-plan.
- ADR 0024 (authentification codée par l'équipe).
