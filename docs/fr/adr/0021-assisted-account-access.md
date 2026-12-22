> **Traduction** de [`adr/0021-assisted-account-access.md`](../../en/adr/0021-assisted-account-access.md). En cas d'écart, la version anglaise fait foi.

# ADR 0021 : Accès assisté au compte d'un utilisateur

- **Statut** : Accepté
- **Date** : 2026-12-21
- **Décideurs** : le groupe
- **Jalon** : après le MVP (rien n'est implémenté)
- **Remplace** : -
- **Remplacé par** : -

## Contexte

Un utilisateur écrit au support : « mes lives Twitch n'arrivent plus ». Pour répondre, un membre de l'équipe
support doit voir le compte, ses services connectés et ses AREA, et parfois en corriger un. Le back-office
([ADR 0018](0018-back-office-separate-site.md)) est l'outil de travail de l'équipe. Cet ADR décide comment il atteint le compte d'un utilisateur sans
jamais lire un secret.

Ce que le code offre aujourd'hui :

- **Sessions** (`identity`). Une session est un jeton aléatoire opaque. Le client le reçoit une seule fois, dans
  le cookie `__Host-area_session` ou comme jeton bearer ; la table `sessions` ne garde que son empreinte
  SHA-256, un utilisateur et une expiration (168 h par défaut, non prolongée par l'usage). Les lignes sont
  supprimées pour de bon ([`identity_init.sql`](../../../server/internal/identity/store/migrations/20261213090000_identity_init.sql)).
- **Jeton interne** ([`authtoken`](../../../server/internal/platform/authtoken/token.go)). À chaque requête,
  `gateway` demande à `identity` l'utilisateur de la session, puis signe un jeton Ed25519 de 60 secondes dont
  les seuls claims sont `iss`, `sub` (l'utilisateur), `iat` et `exp`. Les services détiennent la clé publique et
  n'acceptent un utilisateur d'aucune autre source (section 17 du contrat de code). Il n'existe aucune notion de
  *qui agit*.
- **Flux OAuth** ([`connections.go`](../../../server/internal/gateway/httpapi/connections.go),
  [`authorize.go`](../../../server/internal/connector/app/authorize.go)). `POST /v1/connections` fait
  enregistrer par `connector` un `state` à usage unique lié à l'utilisateur et renvoie l'URL du fournisseur. Le
  callback `GET /v1/oauth/callback` est public, lit lui-même le cookie de session, et `connector` lie les jetons
  à l'utilisateur de cette session. Celui qui valide l'écran de consentement choisit le compte tiers.
- **E-mail** ([`identity/mail`](../../../server/internal/identity/mail/mail.go)). `identity` envoie en SMTP :
  Mailpit en développement (rien ne quitte la machine), Resend dans `compose.prod.yaml`. Seul l'e-mail de
  confirmation existe, en anglais et en français.
- **Aucun journal d'audit** ni **aucun rôle administrateur** n'existent. Les appels en arrière-plan (polling,
  étapes) ne portent aucun jeton ; l'[ADR 0017](0017-service-identity-and-webhooks.md) (Proposé) en prévoit un
  par service.

La passation du design (`design/design-system/passation/README.md`, « Décisions » ; écrans du back-office
`V3BOUserAcces*`) fixe le produit : lecture seule par défaut, modifications seulement après l'approbation d'un
second administrateur, une durée de 15 minutes, 30 minutes ou 1 heure, un bandeau avec le temps restant, un
e-mail à l'ouverture et à la fermeture, un motif et un ticket de support obligatoires. Mot de passe, seconde
étape, jetons, changement d'e-mail, suppression du compte, et envoi d'un message ou lancement d'un AREA à la
place de l'utilisateur sont toujours fermés.

## Pourquoi cette décision mérite un ADR

Elle ajoute une seconde personne à une session qui n'en avait qu'une, ce qui change le jeton interne, les règles
de confiance de chaque service et la section 17 du contrat de code. Une erreur ici donne à un membre de l'équipe
les comptes tiers de l'utilisateur, ou lie le propre compte de ce membre à celui de l'utilisateur. C'est aussi
l'endroit où le RGPD (suppressions définitives) rencontre un journal d'audit qui ne doit pas être modifié.

## Options considérées

| Option | Pour | Contre, pour ce projet |
|---|---|---|
| **A. Pas d'accès assisté** : l'utilisateur fait tout, le support ne fait que conseiller | Rien à construire ni à sécuriser | Beaucoup de problèmes (« une étape est fausse », « rien ne s'exécute ») ne se diagnostiquent pas sans voir l'AREA ; le support devine à partir de captures d'écran |
| **B. Usurpation** : l'agent obtient une session de l'utilisateur | Simple : un chemin `Login` de plus | L'agent peut tout ce que peut l'utilisateur, OAuth compris ; rien dans un appel ne dit que quelqu'un d'autre a agi, donc ni audit ni limite |
| **C. Requêtes en base et scripts** | Aucun code produit | Exactement ce que le verbatim d'ENG-ADMIN interdit (« without opening the database ») ; exige un accès à la base de production, contourne la validation et ne laisse aucune trace dans le produit |
| **D. Un compte support partagé** aux droits étendus | Un seul compte à gérer | Aucun auteur individuel dans le journal, un mot de passe divulgué expose tous les utilisateurs, aucune approbation par une seconde personne possible |
| **E. Un « code support »** que l'utilisateur lit à l'agent, qui entre alors dans le compte | Consentement explicite à chaque accès | Le code joue le rôle d'un mot de passe dicté par chat ou téléphone, donc hameçonnable ; il exige quand même tout ce que demande l'option retenue pour le périmètre et l'audit, et ne permet pas à lui seul de refuser OAuth |
| **F. Session assistée** : une session distincte qui nomme le sujet et l'acteur, limitée dans le temps et le périmètre, auditée | Chaque appel dit qui agit ; chaque service peut appliquer les refus | Un nouveau claim, un nouveau type de session, un circuit d'approbation et un stockage d'audit à construire |

## Décision

**F.** Depuis le back-office, un membre de l'équipe support ouvre une *session assistée* sur un
utilisateur. Il y voit le compte, ses services connectés (nom du compte seulement) et ses AREA.
**Aucun secret n'est jamais visible** : aucun jeton, même masqué, aucun mot de passe, aucune donnée de
seconde étape.

1. **Ouverture.** La demande porte l'utilisateur, un motif et un ticket de support obligatoires, une durée (15
   min, 30 min ou 1 h) et un mode. **Lecture seule** s'ouvre tout de suite. **Avec modifications** s'ouvre
   aussi tout de suite, mais **chaque modification est validée par un second administrateur avant de prendre
   effet** : l'agent la propose, elle est conservée en attente avec sa cible et son motif, et un second
   administrateur l'approuve ou la refuse. Les seules modifications permises sont la mise en pause ou la
   reprise d'un AREA et la correction d'une étape. Un agent ne peut pas valider sa propre modification. (La
   passation du design approuve la session entière ; cet ADR consigne la règle plus stricte, et la passation
   doit s'y aligner.)
2. **Type de session distinct.** `identity` stocke les sessions assistées à part des sessions utilisateur :
   empreinte du jeton, sujet, acteur, mode, motif, ticket, début et expiration ferme. Elle n'est
   jamais prolongée et se termine à l'expiration même si l'onglet reste ouvert. Les sessions de l'utilisateur ne
   sont pas touchées.
3. **Claim d'acteur.** `gateway` reste le seul signataire. Pour une requête d'une session assistée, le jeton
   interne reçoit `act` (l'administrateur, selon la RFC 8693), `aas` (la session assistée) et `mode`.
   `authtoken` renvoie un principal (utilisateur, acteur, session, mode) au lieu d'une chaîne ; un service le
   lit dans le contexte et continue d'utiliser `sub` pour la propriété des données. Un jeton avec `act` est
   refusé par toute méthode non marquée comme autorisée en accès assisté : une nouvelle méthode est donc fermée
   par défaut.
4. **La lecture seule est appliquée deux fois** : `gateway` refuse toute opération qui change un état dans une
   session en lecture seule, et chaque service refuse les opérations fermées quel que soit le mode (identity :
   mot de passe, seconde étape, e-mail, suppression ; aucune opération n'exécute un AREA à la place de
   l'utilisateur).
5. **Aucun flux OAuth dans une session assistée.** `connector` refuse `StartConnection` et `CompleteConnection`
   quand le jeton porte `act`, avec un code d'erreur dédié ; `gateway` répond aussi `403` sur `POST
   /v1/connections` et sur le callback, pour un message clair. L'autorité est `connector` : il possède le
   `state` et il est le seul service qui parle aux fournisseurs, donc une future route ou API du back-office qui
   oublierait la vérification dans `gateway` est quand même refusée. La raison : la personne qui valide l'écran
   de consentement choisit le compte, donc un administrateur lierait *son propre* compte tiers à l'utilisateur.
   À la place, le bouton « Reconnecter » fait envoyer par `identity` un e-mail à l'utilisateur avec un lien vers
   la page des services du client web. Il ne connecte jamais l'utilisateur : celui-ci se connecte normalement et
   reconnecte lui-même.
6. **Les appels en arrière-plan ne portent jamais d'acteur.** Les runs lancés par les hooks agissent pour
   l'utilisateur seul, comme aujourd'hui (et avec le jeton de service de l'ADR 0017 une fois construit). Un
   acteur n'est jamais écrit dans une tâche de la file de travail, donc une session assistée ne peut pas
   planifier un travail qui lui survit.
7. **L'utilisateur est prévenu.** Un e-mail à l'ouverture (prénom de l'agent, motif, durée) et à la fermeture
   (avec les modifications faites, s'il y en a), envoyé par `identity` avec l'expéditeur SMTP existant ;
   l'accès, en cours ou passé, est listé dans le compte de l'utilisateur. Ces e-mails ne contiennent aucun lien
   de connexion.
8. **Journal d'audit.** `gateway` voit chaque requête d'une session assistée et envoie un événement par requête
   à `identity`, qui l'ajoute à une table `audit_events` du schéma `identity` : heure, acteur, sujet, session
   assistée, opération, cible, résultat, identifiant de requête, approbateur et motif. Aucun corps de requête ni
   de réponse n'est stocké. Un trigger refuse `UPDATE` et `DELETE`, comme pour les runs terminés ; seul un rôle
   de rétention purge, après une durée fixée dans le registre de SEC-GDPR. Supprimer un compte supprime ses
   lignes d'audit par ce rôle, et l'export des données d'un utilisateur les inclut.

## Conséquences

**Positives**

- Chaque appel interne dit qui agit et pour qui ; journaux et traces (ADR 0013) peuvent porter l'acteur.
- Le refus d'OAuth se vérifie par un test sur `connector` seul, sans navigateur.
- Cela correspond aux critères 3 (AREA vus sans les jetons) et 4 (modifications auditées avec acteur et heure)
  d'[ENG-ADMIN](../plan/features/fiches-sys-ai-eng.md), et garde la règle de SEC-AUTH selon laquelle un callback
  appartient à la session qui l'a lancé.

**Négatives et coûts acceptés**

- **ENG-ADMIN ne fait pas partie des huit fonctionnalités retenues** ([sélection](../plan/selection-features.md)
  : SEC-AUTH, SEC-GDPR, ENG-ASYNC, ENG-RETRY, AI-PROMPT, AI-REVIEW, SYS-K8S, SYS-OBS). Aucun point du catalogue
  ne paie cette conception aujourd'hui ; elle n'est construite que si le groupe ajoute ENG-ADMIN, ou pour le
  produit lui-même.
- La section 17 du contrat de code doit dire qu'un jeton peut porter un acteur, et la section 1 que le journal
  d'audit vit dans `identity`.
- Le journal d'audit disparaît avec le compte qu'il concerne : une demande d'effacement supprime la preuve des
  accès passés à ce compte. Accepté, puisque les suppressions définitives sont une règle du projet.
- `identity` gagne trois e-mails, un circuit d'approbation et une table qui grossit à chaque requête.

**Suite**

- Les comptes et rôles d'administration de l'ADR 0018 doivent exister d'abord.
- Marquer chaque opération OpenAPI comme lecture, modification ou fermée en accès assisté, et tester qu'un jeton
  avec `act` est refusé sur chaque opération fermée.

## ADR liés

- [ADR 0011](0011-architecture-microservices-grpc.md) : services, gateway seul point d'entrée.
- [ADR 0013](0013-observabilite-otel-grafana-glitchtip.md) : observabilité, qui ne doit contenir aucun secret.
- [ADR 0017](0017-service-identity-and-webhooks.md) : identité de service pour les appels en arrière-plan.
- ADR 0018 : le back-office (écrit en même temps).

