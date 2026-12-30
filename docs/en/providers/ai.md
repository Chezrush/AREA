# AI

Code: `server/internal/connector/providers/ai/`. Prompts: [`prompts/`](../../../prompts/README.md).

AI gives a text to a model, with an instruction taken from a versioned file. It has no account to
connect. The only model today is deterministic: it applies the rules written in the prompt, so nothing
leaves the machine.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `classify` | reaction | `text` (up to 10,000 characters), `prompt_name`, `prompt_version` | `category` |

`classify` finds the category of a message, for example of a new e-mail or a new issue. A condition can
then test `{{ node_<id>.category }}`.

| `prompt_name` | Categories |
| --- | --- |
| `sort_messages` | `urgent`, `billing`, `other` |

`v1` knows English words only, `v2` knows English and French ones, and `v3` also recognizes a few ways to
say that a message is not urgent. The [comparisons](../features/ai-prompt.md#5-dated-comparisons-are-committed) measure them.

## Prompt versions

- The versions offered by `/about.json` are the files of `prompts/<name>/`, read when `connector` starts.
  A file that cannot be used stops the start, with its name in the error.
- The version is a parameter of the step. Another one is refused when the workflow is saved (422,
  `workflow.invalid_param`).
- A version merged into `main` is neither edited nor deleted: the workflows that name it would change
  or fail. A correction is a new version ([rule](../../../prompts/README.md)).
- A version given by a reference (`{{ … }}`) is only known when the workflow runs: an unknown one then
  fails the step.

## Go back to an older version

1. Save the workflow with the older version in the step: `PUT /api/v1/workflows/{workflowId}`
   ([command](../features/ai-prompt.md#2-the-version-is-configuration-and-a-rollback-applies-to-the-next-run)).
   The builder chooses a version when a workflow is created, but cannot open a saved one yet.
2. The next run uses it. Nothing is rebuilt nor restarted, and a run already created keeps its version.

`GET /api/v1/runs/{runId}` shows `prompt_name` and `prompt_version` in the `inputs` of the step.
`server/internal/e2e/prompt_test.go` plays this scenario, from `v2` back to `v1`.

## Compare two versions

`make prompt-compare A=v1 B=v2`, from the repository root, prints the accuracy of both versions on the
same labeled messages ([how it works](../../../prompts/README.md)). It calls the `classify` reaction, as
a workflow does, and needs neither a running stack nor a network.

## Configuration

| Variable | Default | Role |
| --- | --- | --- |
| `CONNECTOR_AI_MODEL_IMPL` | `deterministic` | Model used; `connector` does not start with an unknown value |
| `CONNECTOR_AI_PROMPTS_DIR` | `/etc/area/prompts` | Folder of the prompts, where Compose mounts `prompts/` |

## Rules

- The instruction and the text of the message are two separate fields of the request to the model.
- An answer that is not a category of the prompt fails the step with `provider.rejected`: it is never
  published.
- An empty message is accepted, as the body of an issue without a description: it gets the last category.
- The reaction has no side effect, so retrying it is always safe.

## Limits

- The labeled messages are few and were written by the team: the accuracy compares two versions, it does
  not say how the prompt does on real messages.
- The deterministic model looks for whole words. It understands no sentence: "this isn't
  urgent" is `urgent`, even with `v3`, which only knows a few phrases such as "not urgent".
- AI does not count towards the number of services required by the subject (S ≥ 5): it reaches no third
  party. It has no action, so it cannot start a workflow.
