> **Traduction** de [`ai-prompt.md`](../../en/features/ai-prompt.md). En cas d'écart, la version anglaise fait foi.

# AI-PROMPT : des prompts versionnés

Où observer chacun des cinq critères d'AI-PROMPT. Les commandes se lancent à la racine du dépôt. La réaction
est décrite dans [IA](../providers/ai.md), et le format des fichiers dans
[`prompts/README.md`](../../../prompts/README.md). Les critères sont cités dans la langue du sujet.

## 1. Les prompts sont des fichiers versionnés, hors du code source

> Every instruction sent to a model lives in a versioned artifact outside the source code, with a version
> identifier and a date.

Un fichier par version, `prompts/<nom>/<version>.yaml`, avec son `id` et sa `date` :

```sh
head -2 prompts/sort_messages/*.yaml
```

- `connector` ne démarre pas avec un fichier sans `id` ou sans `date`, et son erreur nomme le fichier
  (`TestAnUnusablePromptIsRefusedWithItsFile`).
- `TestNoInstructionIsInTheSourceCode` cherche chaque ligne de chaque prompt dans les fichiers Go de `server/`.

Les deux tests sont dans [`ai_test.go`](../../../server/internal/connector/providers/ai/ai_test.go).

## 2. La version est de la configuration, et un retour arrière s'applique au run suivant

> The version a node uses is configuration, and a rollback takes effect on the next run without touching the
> source code.

La version est le paramètre `prompt_version` de l'étape `classify`. Le builder propose les versions à la
création d'un workflow. Il ne sait pas encore rouvrir un workflow enregistré, donc le retour arrière passe
par l'API :

1. Changer la version de l'étape et enregistrer :

   ```sh
   api=http://localhost:8080/api/v1/workflows/<workflowId>
   curl -s "$api" -H 'Authorization: Bearer <token>' |
     jq '{name, graph} | (.graph.nodes[] | select(.componentId == "classify") | .params.prompt_version) = "v1"' |
     curl -s -X PUT "$api" -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d @-
   ```

2. Le run suivant l'utilise. Aucun service ne redémarre. Un run déjà créé garde la version avec laquelle il a
   commencé.
3. `GET /api/v1/runs/{runId}` montre `prompt_name` et `prompt_version` dans les `inputs` de l'étape.

Une version qui n'existe pas est refusée à l'enregistrement : `422`, avec une erreur qui désigne
`prompt_version`.

`TestAPromptVersionIsRolledBackOnTheNextRun`
([`prompt_test.go`](../../../server/internal/e2e/prompt_test.go)) joue tout le scénario avec les vrais
`connector`, `workflow` et `engine` : un run en `v2`, le retour arrière, un run en `v1`, puis une version refusée.

## 3. Une commande compare deux versions

> One command runs two versions over a committed set of at least ten inputs and prints the same named measure
> for each, side by side.

```sh
make prompt-compare A=v2 B=v3
```

Elle affiche l'exactitude (`accuracy`) des deux versions sur les 16 messages de
[`messages.yaml`](../../../prompts/sort_messages/inputs/messages.yaml), puis chaque réponse.
`TestEveryPromptHasLabelledInputs` échoue si un prompt a moins de dix messages.

## 4. Aucun modèle n'est nécessaire

> The command runs with no model available, on a deterministic implementation this requirement carries. Neither
> AI-NODE nor AI-EVAL is required, and a deterministic implementation shared with them counts once.

`Deterministic`, dans [`model.go`](../../../server/internal/connector/providers/ai/model.go), applique les
règles écrites dans le prompt lui-même, donc deux versions peuvent donner deux réponses. Il n'ouvre aucune
connexion : `TestClassifyFollowsTheVersionOfThePrompt` lui donne un client HTTP qui fait échouer le test à la
moindre requête, et demande tout deux fois pour vérifier que la réponse est la même.

La commande marche aussi réseau coupé, une fois que `make prompt-compare` a tourné une première fois et rempli
le cache de Go :

```sh
docker run --rm --network none -v "$PWD/server":/src/server -v "$PWD/authkit":/src/authkit \
  -v "$PWD/prompts":/src/prompts:ro -w /src/server -v area-gomod:/go/pkg/mod -v area-gocache:/root/.cache/go-build \
  golang:1.27-alpine go run ./internal/connector/providers/ai/promptcompare -a v2 -b v3
```

## 5. Des comparaisons datées sont commitées

> At least two dated comparisons are committed with the version identifiers they compared.

| Date | Versions | Exactitude |
| --- | --- | --- |
| 2026-12-29 | [`v1` et `v2`](../../en/features/ai-prompt/comparisons/2026-12-29-v1-vs-v2.md) | 43,8 % → 81,2 % |
| 2026-12-29 | [`v2` et `v3`](../../en/features/ai-prompt/comparisons/2026-12-29-v2-vs-v3.md) | 81,2 % → 93,8 % |

Pour en ajouter une : lancer la commande, et commiter sa sortie dans `AAAA-MM-JJ-<a>-vs-<b>.md` avec ce que
change la nouvelle version. Une comparaison est une trace : elle n'est pas réécrite quand des messages
s'ajoutent.

## Limites

- Les 16 messages sont inventés, et `v3` a été écrite après lecture des erreurs de `v2` sur ces messages.
  L'exactitude compare des versions, elle ne prédit pas le résultat sur de vrais messages.
- Le modèle déterministe cherche des mots et ne comprend aucune phrase.
- Une version donnée par une référence (`{{ … }}`) est contrôlée à l'exécution, pas à l'enregistrement.
- Rien dans la CI n'empêche de modifier une version fusionnée : la règle de
  [`prompts/README.md`](../../../prompts/README.md) se vérifie en relecture.
