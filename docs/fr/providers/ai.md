> **Traduction** de [`docs/en/providers/ai.md`](../../en/providers/ai.md). En cas d'écart, la version anglaise fait foi.

# IA

Code : `server/internal/connector/providers/ai/`. Prompts : [`prompts/`](../../../prompts/README.md).

IA donne un texte à un modèle, avec une instruction prise dans un fichier versionné. Aucun compte n'est à
connecter. Le seul modèle aujourd'hui est déterministe : il applique les règles écrites dans le prompt,
donc rien ne quitte la machine.

## Composants

| Composant | Type | Paramètres | Clés publiées |
| --- | --- | --- | --- |
| `classify` | réaction | `text` (10 000 caractères au plus), `prompt_name`, `prompt_version` | `category` |

`classify` trouve la catégorie d'un message, par exemple d'un nouvel e-mail ou d'une nouvelle issue. Une
condition peut ensuite tester `{{ node_<id>.category }}`.

| `prompt_name` | Catégories |
| --- | --- |
| `sort_messages` | `urgent`, `billing`, `other` |

`v1` ne connaît que des mots anglais, `v2` connaît des mots anglais et français, et `v3` reconnaît aussi
quelques façons de dire qu'un message n'est pas urgent. Les
[comparaisons](../features/ai-prompt.md#5-des-comparaisons-datées-sont-commitées) les mesurent.

## Versions des prompts

- Les versions proposées par `/about.json` sont les fichiers de `prompts/<nom>/`, lus au démarrage de
  `connector`. Un fichier inutilisable empêche le démarrage, avec son nom dans l'erreur.
- La version est un paramètre de l'étape. Une autre version est refusée à l'enregistrement du workflow
  (422, `workflow.invalid_param`).
- Une version fusionnée dans `main` n'est ni modifiée ni supprimée : les workflows qui la nomment
  changeraient ou échoueraient. Une correction est une nouvelle version
  ([règle](../../../prompts/README.md)).
- Une version donnée par une référence (`{{ … }}`) n'est connue qu'à l'exécution : inconnue, elle fait
  alors échouer l'étape.

## Revenir à une version plus ancienne

1. Enregistrer le workflow avec l'ancienne version dans l'étape : `PUT /api/v1/workflows/{workflowId}`
   ([commande](../features/ai-prompt.md#2-la-version-est-de-la-configuration-et-un-retour-arrière-sapplique-au-run-suivant)).
   Le builder choisit une version à la création d'un workflow, mais ne sait pas encore rouvrir un workflow
   enregistré.
2. Le run suivant l'utilise. Rien n'est reconstruit ni redémarré, et un run déjà créé garde sa version.

`GET /api/v1/runs/{runId}` montre `prompt_name` et `prompt_version` dans les `inputs` de l'étape.
`server/internal/e2e/prompt_test.go` joue ce scénario, de `v2` à `v1`.

## Comparer deux versions

`make prompt-compare A=v1 B=v2`, à la racine du dépôt, affiche l'exactitude (`accuracy`) des deux versions
sur les mêmes messages étiquetés ([fonctionnement](../../../prompts/README.md)). La commande appelle la
réaction `classify`, comme un workflow, et n'a besoin ni d'une pile lancée ni du réseau.

## Configuration

| Variable | Défaut | Rôle |
| --- | --- | --- |
| `CONNECTOR_AI_MODEL_IMPL` | `deterministic` | Modèle utilisé ; `connector` ne démarre pas avec une valeur inconnue |
| `CONNECTOR_AI_PROMPTS_DIR` | `/etc/area/prompts` | Dossier des prompts, où Compose monte `prompts/` |

## Règles

- L'instruction et le texte du message sont deux champs séparés de la requête au modèle.
- Une réponse qui n'est pas une catégorie du prompt fait échouer l'étape avec `provider.rejected` : elle
  n'est jamais publiée.
- Un message vide est accepté, comme le texte d'une issue sans description : il reçoit la dernière catégorie.
- La réaction n'a aucun effet de bord : la réessayer est toujours sans risque.

## Limites

- Les messages étiquetés sont peu nombreux et écrits par l'équipe : l'exactitude compare deux versions,
  elle ne dit pas ce que vaut le prompt sur de vrais messages.
- Le modèle déterministe cherche des mots entiers. Il ne comprend pas les phrases :
  « this isn't urgent » donne `urgent`, même avec `v3`, qui ne connaît que quelques expressions comme
  « not urgent ».
- IA ne compte pas dans le nombre de services exigé par le sujet (S ≥ 5) : il n'appelle aucun tiers. Il
  n'a aucune action, donc il ne peut pas démarrer un workflow.
