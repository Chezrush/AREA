# Le fichier d'un workflow (`.area.json`)

> **Traduction** de [`docs/en/server/area-file-format.md`](../../en/server/area-file-format.md). En cas d'écart, la version anglaise fait foi.

Un workflow peut sortir d'AREA sous la forme d'un seul fichier JSON et être importé par quelqu'un d'autre.
Cette page est la référence du format, version 1. Le JSON Schema du fichier est `WorkflowFile` dans
[`server/api/openapi.yaml`](../../../server/api/openapi.yaml), et un vrai fichier sert de test :
[`triage.area.json`](../../../server/internal/workflow/app/portable/testdata/triage.area.json).

- Type de média : `application/vnd.area.workflow+json`. Extension : `.area.json`. Encodage : UTF-8.
- Export : `GET /v1/workflows/{workflowId}/export`. Import : `POST /v1/workflows/import`.

## Champs

| Champ | Contenu |
|---|---|
| `format` | Toujours `area.workflow` |
| `formatVersion` | `1` |
| `name`, `description` | Ceux du workflow. `description` est absent quand il n'y en a pas |
| `graph` | `nodes` et `edges`, avec les mêmes champs et valeurs que l'API : les étapes, leur ordre, la condition, les validations, les textes et les valeurs insérées (`{{ trigger.title }}`) |
| `settings` | Les paramètres laissés de côté, sous la forme `{ "nodeId", "param" }` : celui qui importe le fichier les remplit. Absent quand il n'y en a pas |
| `integrity` | `{ "algorithm": "sha256", "digest": "<64 chiffres hexadécimaux>" }` |

Il n'y a pas de liste des services : les nœuds les nomment, et une seconde liste pourrait contredire la
première. Il n'y a pas non plus de date d'export ni de version du catalogue, pour qu'une version d'un
workflow donne toujours les mêmes octets.

## Ce qui n'est jamais dans le fichier

- Les comptes, les connexions et leurs jetons. Un graphe n'en contient aucun : un nœud nomme un service,
  pas une connexion.
- Les identifiants de l'utilisateur, du workflow et de ses versions, et l'historique de ses exécutions.
- La valeur d'un paramètre que le manifeste de son service marque `personal: true`
  ([ADR 0015](../adr/0015-provider-manifests.md)), comme un dépôt GitHub ou une playlist Spotify. Il va
  dans `settings`. Une valeur qui est une référence et rien d'autre (`{{ trigger.repository }}`) ne nomme
  aucun compte : elle reste.
- Toute valeur d'un composant ou d'un paramètre qui n'est plus dans le catalogue : rien ne dit si elle est
  personnelle.

**Limite** : les textes sont exportés tels qu'ils ont été saisis, tout comme la valeur à laquelle une
condition compare. Un utilisateur qui écrit un mot de passe dans un message, ou une condition sur l'adresse
e-mail de quelqu'un, l'exporte avec le workflow. Un client devrait le dire avant le partage du fichier.

## Intégrité : ce que l'empreinte prouve

L'empreinte est le SHA-256 du fichier sans son champ `integrity`, dans le JSON canonique de la
[RFC 8785](https://www.rfc-editor.org/rfc/rfc8785). Changer l'indentation ou l'ordre des champs ne la change
pas ; changer un caractère d'une valeur la change.

| Option | Détecte un accident | Détecte une falsification | Fonctionne entre deux serveurs AREA |
|---|---|---|---|
| **Empreinte SHA-256** (retenue) | oui | **non** : celui qui modifie le fichier peut recalculer l'empreinte | oui |
| HMAC avec une clé du serveur | oui | oui | non : seul le serveur qui a écrit le fichier a la clé |
| Signature avec une paire de clés | oui | oui | seulement si chaque serveur connaît la clé publique des autres et lui fait confiance |

L'empreinte est retenue parce qu'un fichier est fait pour circuler, entre utilisateurs et entre serveurs, et
parce qu'aucune décision ne dépend de son auteur. Un fichier importé n'est jamais cru : il passe par les
contrôles d'un workflow saisi à la main, c'est une donnée qui n'est jamais exécutée, et il n'agit qu'avec
les comptes de l'utilisateur qui l'importe. Une empreinte qui correspond dit « ce fichier n'est pas abîmé »,
jamais « ce fichier est sûr » ni « ce fichier vient d'AREA ».

## Versions

`formatVersion` est un entier, augmenté seulement quand un lecteur plus ancien pourrait mal comprendre le
fichier.

- Un serveur lit la version qu'il écrit et la précédente. Aujourd'hui, il n'y a que la version 1.
- Une version qu'il ne connaît pas, plus ancienne ou plus récente, est refusée, et l'erreur nomme la
  version. Un fichier n'est jamais lu en partie.
- Un champ que la version 1 ne décrit pas est refusé aussi : rien dans un fichier n'est ignoré en silence.
  C'est pourquoi les nœuds `review` ont gardé la version 1 : un serveur plus ancien refuse un tel fichier, il
  ne peut pas mal le comprendre.
- `onTimeout` d'un nœud `review` est facultatif dans l'API et obligatoire dans un fichier, qui n'a pas de
  valeur par défaut.
- Une nouvelle version arrive avec un nouveau fichier de référence. Celui de la version précédente reste, et
  prouve qu'elle est toujours lue.

## Importer

Le corps est `{ "file", "params", "name", "enabled", "dryRun" }`, où `file` est le contenu du fichier tel quel.
Les contrôles se suivent dans cet ordre, et le premier qui échoue donne le code du `422` :

| Contrôle | Code |
|---|---|
| C'est un fichier de workflow | `import.invalid_format` |
| Sa version est connue | `import.unsupported_version` |
| L'empreinte correspond | `import.integrity_failed` |
| Il suit sa version : aucun champ inconnu, et chaque réglage nomme un déclencheur ou une réaction et un paramètre sans valeur | `import.invalid_format` |
| Des valeurs ne sont données que pour les réglages du fichier | `request.validation_failed` |
| Les règles d'un enregistrement : structure, composants du catalogue, paramètres, références | `request.validation_failed`, avec le nœud de chaque erreur |
| Le nom ne contient aucun caractère de contrôle ni aucun caractère qui inverse le sens de lecture, sauf si `name` le remplace. La description non plus | `request.validation_failed` |
| Un paramètre `personal` n'a pas de valeur, ou une référence et rien d'autre | `request.validation_failed`, avec `workflow.invalid_param` |
| L'utilisateur a connecté chaque service qui demande un compte | `import.service_missing`, avec une erreur et un `serviceId` par service |

Le workflow est ensuite créé par le même code que `POST /v1/workflows`, en une transaction, en pause sauf si
`enabled` vaut true. Rien n'est stocké avant, donc un refus ne laisse rien derrière lui. Quand
`engine` ne peut pas être prévenu, la réponse est `503` et le workflow est enregistré : répéter la requête avec
la même `Idempotency-Key` termine le travail sans second workflow. La clé est cherchée avant la lecture du
fichier, et une répétition rend le workflow tel qu'il est maintenant, ou `404 workflow.not_found` s'il a été
supprimé.

Avec `dryRun: true`, rien n'est créé. La réponse liste les services avec ce que l'utilisateur a de chacun
(`connected`, `needs_reauth`, `missing`, `not_needed`) et les réglages avec leur libellé. Un client affiche ce
formulaire, puis envoie le même fichier avec `params`. Un essai ne compte pas les workflows de
l'utilisateur : le vrai import peut encore répondre `409 workflow.limit_reached`.

**Où le workflow écrit.** N'importe qui peut modifier un fichier et recalculer son empreinte, par exemple pour
commenter son propre dépôt avec l'objet de chaque e-mail de celui qui l'importe. Un fichier ne peut donc pas
nommer un compte : c'est l'utilisateur qui choisit le dépôt. Une référence est permise, parce qu'un export la
garde, mais sa valeur vient d'une étape précédente que l'auteur a choisie. L'essai liste ces paramètres dans
`personalParams`, et un client les montre avant l'import.

Limites : la requête fait au plus 1 Mio, et le graphe suit les limites d'un enregistrement (100 nœuds,
256 Kio). Un fichier n'est pas limité à 256 Kio, parce qu'un fichier indenté peut être plus gros que son
graphe.

Un réglage dont le paramètre n'est plus dans le catalogue est ignoré : l'export le liste, et il n'y a plus rien
à remplir. L'essai ne le montre pas, et une valeur donnée pour lui est refusée avec `workflow.invalid_param`.
