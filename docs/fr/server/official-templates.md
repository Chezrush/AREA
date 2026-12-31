# Les modèles officiels du Store

> **Traduction** de [`docs/en/server/official-templates.md`](../../en/server/official-templates.md). En cas d'écart, la version anglaise fait foi.

Un modèle est un workflow prêt à installer : l'utilisateur connecte les services nécessaires, remplit quelques
réglages et obtient son propre workflow. Les écrans Store des clients web et mobile les lisent par l'API.

- Fichiers : [`server/templates/`](../../../server/templates), un fichier JSON par modèle, embarqué dans
  `workflow`.
- `GET /v1/store/templates` : liste et recherche. `GET /v1/store/templates/{slug}` : un modèle, avec ce que
  l'utilisateur a de chaque service et ce qu'il doit remplir.
- `GET /og/templates/{slug}.png` : l'image d'un lien vers le modèle ([ADR 0029](../adr/0029-share-images.md)),
  dessinée depuis son nom, son résumé, sa couleur et ses services. Rien à ajouter pour un nouveau modèle.

## Le fichier

Le nom du fichier est le slug du modèle (`share-your-sound.json`). Un champ inconnu, une langue absente ou un
texte trop long arrête `workflow` au démarrage.

| Champ | Contenu |
|---|---|
| `version`, `updatedAt` | Augmenter la version et mettre la date à chaque changement |
| `category` | `dev`, `streaming`, `music` ou `organization` |
| `color` | Un jeton de couleur : `mandarine`, `curacao`, `litchi`, `pistache`, `grenadine`, `orgeat` ou `cassis` |
| `featured` | `true` pour le montrer en premier. Absent sinon |
| `name` (100 caractères), `summary` (280), `description` (2000) | `{ "en", "fr" }` |
| `steps` | Le titre de chaque nœud, par identifiant de nœud |
| `settings` | Ce que l'utilisateur remplit : `nodeId`, `param`, `label`, et soit une `suggestion` dans les deux langues, soit un `example` |
| `graph` | Le graphe d'un [fichier de workflow](area-file-format.md). Un paramètre qui est un réglage n'y a pas de valeur |

Une `suggestion` est une valeur qui marche telle quelle, comme le texte d'un message. Un `example` montre la
forme d'une valeur que seul l'utilisateur connaît, comme le nom d'un dépôt. Chaque paramètre marqué `personal`
dans le manifeste de son service doit être un réglage : le test ci-dessous le vérifie.

Une condition compare les textes tels quels : `contains` avec `bug` ne trouve pas `Bug`. Un modèle qui en utilise
une le dit dans son résumé, dans sa description et dans le titre de l'étape.

## Ajouter un modèle

1. Écrire le fichier avec les actions et les réactions du catalogue.
2. Lancer `make -C server test`. `TestEveryOfficialTemplateIsAValidWorkflow` enregistre chaque modèle dans
   chaque langue par l'API publique, avec la vraie validation et le vrai catalogue.

Le même test échoue quand un changement de manifeste casse un modèle : c'est donc vu avant la fusion.
`workflow` ne vérifie pas les composants au démarrage : il lui faudrait `connector`, qui peut être arrêté à ce
moment, et un modèle ne doit pas arrêter les workflows des utilisateurs.

## Publier et mettre à la une

Un modèle d'une version livrée est publié. La table `workflow.template_listings` change cela sans livraison :
une ligne donne le `published` et le `featured` d'un slug, et l'emporte sur le fichier. Aucune API ne l'écrit
encore : le back-office le fera (#463). D'ici là, avec le rôle `workflow` :

```sql
INSERT INTO template_listings (id, slug, published, featured) VALUES (uuidv7(), 'your-anthem', false, false);
```

Un modèle dépublié quitte la liste et répond `404 store.not_found`. Les workflows créés à partir de lui ne
changent pas : ce sont des workflows ordinaires.

## Installer

`POST /v1/store/templates/{slug}/install` prend `{ "params", "language", "name", "enabled" }` et crée un
workflow ordinaire avec le code d'un [import](area-file-format.md) : les règles d'un enregistrement, puis les
services, puis la création, en pause sauf si `enabled` vaut true. Un refus ne crée rien.
Avec une `Idempotency-Key`, une répétition rend le workflow tel qu'il est maintenant, même si le modèle a changé
ou quitté le Store depuis, ou `404 workflow.not_found` si le workflow a été supprimé.

- `language` (`en` par défaut) choisit le nom, la description (le résumé du modèle) et les suggestions.
- Un réglage absent prend sa suggestion. Un réglage envoyé vide reste vide : s'il est obligatoire, la réponse
  est `validation.required` avec son nœud et son champ.
- Un service non connecté donne `422 store.service_missing`, avec une erreur et un `serviceId` par service.
- Un utilisateur a un seul compte par service : il n'y a donc pas de compte à choisir.
- Une version suivante du modèle ne change pas les workflows déjà installés.

## Recherche

`q` est cherché dans le nom et dans le résumé, dans les deux langues. La casse, les accents et la forme de
l'apostrophe ne comptent pas : `like` trouve `liké`, et `l'heure` trouve `l’heure`. Les modèles sont cherchés en mémoire : ce sont quelques dizaines de
fichiers, déjà chargés. `category` et `serviceId` réduisent la liste. Les modèles à la une viennent d'abord,
puis les slugs dans l'ordre.
