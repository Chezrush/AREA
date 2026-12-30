# AI-PROMPT: versioned prompts

French translation: [docs/fr/features/ai-prompt.md](../../fr/features/ai-prompt.md). This English file wins if they differ.

Where each of the five criteria of AI-PROMPT can be observed. Run the commands from the repository root.
The reaction itself is described in [AI](../providers/ai.md), the format of the files in
[`prompts/README.md`](../../../prompts/README.md).

## 1. Prompts are versioned files outside the source code

> Every instruction sent to a model lives in a versioned artifact outside the source code, with a version
> identifier and a date.

One file per version, `prompts/<name>/<version>.yaml`, with its `id` and its `date`:

```sh
head -2 prompts/sort_messages/*.yaml
```

- `connector` does not start with a file that has no `id` or no `date`, and its error names the file
  (`TestAnUnusablePromptIsRefusedWithItsFile`).
- `TestNoInstructionIsInTheSourceCode` looks for every line of every prompt in the Go files of `server/`.

Both tests are in [`ai_test.go`](../../../server/internal/connector/providers/ai/ai_test.go).

## 2. The version is configuration, and a rollback applies to the next run

> The version a node uses is configuration, and a rollback takes effect on the next run without touching the
> source code.

The version is the parameter `prompt_version` of the `classify` step. The builder lists the versions when a
workflow is created. It cannot open a saved workflow yet, so going back to an older version uses the API:

1. Change the version of the step and save:

   ```sh
   api=http://localhost:8080/api/v1/workflows/<workflowId>
   curl -s "$api" -H 'Authorization: Bearer <token>' |
     jq '{name, graph} | (.graph.nodes[] | select(.componentId == "classify") | .params.prompt_version) = "v1"' |
     curl -s -X PUT "$api" -H 'Authorization: Bearer <token>' -H 'Content-Type: application/json' -d @-
   ```

2. The next run uses it. No service restarts. A run already created keeps the version it started with.
3. `GET /api/v1/runs/{runId}` shows `prompt_name` and `prompt_version` in the `inputs` of the step.

A version that does not exist is refused on save: `422`, with an error that points to `prompt_version`.

`TestAPromptVersionIsRolledBackOnTheNextRun`
([`prompt_test.go`](../../../server/internal/e2e/prompt_test.go)) plays the whole scenario with the real
`connector`, `workflow` and `engine`: a run with `v2`, the rollback, a run with `v1`, then a refused version.

## 3. One command compares two versions

> One command runs two versions over a committed set of at least ten inputs and prints the same named measure
> for each, side by side.

```sh
make prompt-compare A=v2 B=v3
```

It prints the `accuracy` of both versions on the 16 messages of
[`messages.yaml`](../../../prompts/sort_messages/inputs/messages.yaml), then each answer.
`TestEveryPromptHasLabelledInputs` fails if a prompt has fewer than ten messages.

## 4. No model is needed

> The command runs with no model available, on a deterministic implementation this requirement carries. Neither
> AI-NODE nor AI-EVAL is required, and a deterministic implementation shared with them counts once.

`Deterministic`, in [`model.go`](../../../server/internal/connector/providers/ai/model.go), applies the rules
written in the prompt itself, so two versions can give two answers. It opens no connection:
`TestClassifyFollowsTheVersionOfThePrompt` gives it an HTTP client that fails the test on any request, and
asks everything twice to check that the answer is the same.

The command also runs with the network cut, once `make prompt-compare` has run a first time and filled the
Go cache:

```sh
docker run --rm --network none -v "$PWD/server":/src/server -v "$PWD/authkit":/src/authkit \
  -v "$PWD/prompts":/src/prompts:ro -w /src/server -v area-gomod:/go/pkg/mod -v area-gocache:/root/.cache/go-build \
  golang:1.27-alpine go run ./internal/connector/providers/ai/promptcompare -a v2 -b v3
```

## 5. Dated comparisons are committed

> At least two dated comparisons are committed with the version identifiers they compared.

| Date | Versions | Accuracy |
| --- | --- | --- |
| 2026-12-29 | [`v1` and `v2`](ai-prompt/comparisons/2026-12-29-v1-vs-v2.md) | 43.8 % → 81.2 % |
| 2026-12-29 | [`v2` and `v3`](ai-prompt/comparisons/2026-12-29-v2-vs-v3.md) | 81.2 % → 93.8 % |

To add one: run the command, and commit its output as `YYYY-MM-DD-<a>-vs-<b>.md` with what the new version
changes. A comparison is a record: it is not rewritten when messages are added later.

## Limits

- The 16 messages are invented, and `v3` was written after reading the errors of `v2` on them. The accuracy
  compares versions, it does not predict the result on real messages.
- The deterministic model looks for words and understands no sentence.
- A version given by a reference (`{{ … }}`) is checked when the workflow runs, not when it is saved.
- Nothing in the CI prevents a merged version from being edited: the rule of
  [`prompts/README.md`](../../../prompts/README.md) is checked in review.
