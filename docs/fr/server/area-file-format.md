# Le fichier d'un workflow (`.area.json`)

> **Traduction** de [`docs/en/server/area-file-format.md`](../../en/server/area-file-format.md). En cas d'écart, la version anglaise fait foi.

Un workflow peut sortir d'AREA sous la forme d'un seul fichier JSON et être importé par quelqu'un d'autre.
Cette page est la référence du format, version 1. Le JSON Schema du fichier est `WorkflowFile` dans
[`server/api/openapi.yaml`](../../../server/api/openapi.yaml), et un vrai fichier sert de test :
[`triage.area.json`](../../../server/internal/workflow/app/portable/testdata/triage.area.json).

- Type de média : `application/vnd.area.workflow+json`. Extension : `.area.json`. Encodage : UTF-8.
- Export : `GET /v1/workflows/{workflowId}/export`.

## Champs

| Champ | Contenu |
|---|---|
| `format` | Toujours `area.workflow` |
| `formatVersion` | `1` |
| `name`, `description` | Ceux du workflow. `description` est absent quand il n'y en a pas |
| `graph` | `nodes` et `edges`, avec les mêmes champs et valeurs que l'API : les étapes, leur ordre, la condition, les textes et les valeurs insérées (`{{ trigger.title }}`) |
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
- Une nouvelle version arrive avec un nouveau fichier de référence. Celui de la version précédente reste, et
  prouve qu'elle est toujours lue.
