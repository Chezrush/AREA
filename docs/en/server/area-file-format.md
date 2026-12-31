# The workflow file (`.area.json`)

French translation: [area-file-format.md](../../fr/server/area-file-format.md).

A workflow can leave AREA as one JSON file and be imported by somebody else. This page is the reference of
the format, version 1. The JSON Schema of the file is `WorkflowFile` in
[`server/api/openapi.yaml`](../../../server/api/openapi.yaml), and a real file is kept as a test in
[`triage.area.json`](../../../server/internal/workflow/app/portable/testdata/triage.area.json).

- Media type: `application/vnd.area.workflow+json`. Extension: `.area.json`. Encoding: UTF-8.
- Export: `GET /v1/workflows/{workflowId}/export`. Import: `POST /v1/workflows/import`.

## Fields

| Field | Content |
|---|---|
| `format` | Always `area.workflow` |
| `formatVersion` | `1` |
| `name`, `description` | Those of the workflow. `description` is absent when there is none |
| `graph` | `nodes` and `edges`, with the same fields and values as in the API: the steps, their order, the condition, the reviews, the texts and the inserted values (`{{ trigger.title }}`) |
| `settings` | The parameters left out, as `{ "nodeId", "param" }`: whoever imports the file fills them in. Absent when there is none |
| `integrity` | `{ "algorithm": "sha256", "digest": "<64 hexadecimal digits>" }` |

There is no list of services: the nodes name them, and a second list could contradict the first. There is
no export date and no version of the catalogue either, so that one version of a workflow always gives the
same bytes.

## What is never in the file

- The accounts, the connections and their tokens. A graph holds none: a node names a service, not a
  connection.
- The identifiers of the user, of the workflow and of its versions, and the history of its runs.
- The value of a parameter that the manifest of its service marks `personal: true`
  ([ADR 0015](../adr/0015-provider-manifests.md)), such as a GitHub repository or a Spotify playlist. It
  goes in `settings` instead. A value that is one reference and nothing else (`{{ trigger.repository }}`)
  names no account, so it stays.
- Every value of a component or of a parameter that is no longer in the catalogue: nothing tells whether it
  is personal.

**Limit**: the texts are exported as they were typed, and so is the value that a condition compares with. A
user who writes a password in a message, or a condition on the e-mail address of somebody, exports it with
the workflow. A client should say so before the file is shared.

## Integrity: what the digest proves

The digest is the SHA-256 of the file without its `integrity` field, in the canonical JSON of
[RFC 8785](https://www.rfc-editor.org/rfc/rfc8785). Changing the indentation or the order of the fields
does not change it; changing one character of a value does.

| Option | Detects an accident | Detects a forgery | Works between two AREA servers |
|---|---|---|---|
| **SHA-256 digest** (chosen) | yes | **no**: whoever edits the file can compute the digest again | yes |
| HMAC with a key of the server | yes | yes | no: only the server that wrote the file has the key |
| Signature with a key pair | yes | yes | only if each server knows and trusts the public key of the others |

The digest was chosen because a file is meant to travel, between users and between servers, and because no
decision relies on who wrote it. An imported file is never trusted: it goes through the checks of a workflow
typed by hand, it is data and is never executed, and it only acts with the accounts of the user who imports
it. A digest that matches says "this file was not damaged", never "this file is safe" or "this file comes
from AREA".

## Versions

`formatVersion` is one integer, raised only when an older reader could misunderstand the file.

- A server reads the version it writes and the one before. Today there is only version 1.
- A version it does not know, older or newer, is refused, and the error names the version. A file is
  never read in part.
- A field that version 1 does not describe is refused too: nothing in a file is ignored in silence. This is
  why the `review` nodes kept version 1: a server from before them refuses such a file, it cannot misread it.
- `onTimeout` of a `review` is optional in the API and required in a file, which has no default value.
- A new version comes with a new golden file. The one of the version before stays, and proves that it is
  still read.

## Importing

The body is `{ "file", "params", "name", "enabled", "dryRun" }`, where `file` is the content of the file as it
is. The checks run in this order and the first one that fails gives the code of the `422`:

| Check | Code |
|---|---|
| It is a workflow file | `import.invalid_format` |
| Its version is known | `import.unsupported_version` |
| The digest matches | `import.integrity_failed` |
| It follows its version: no unknown field, and each setting names a trigger or a reaction and a parameter without a value | `import.invalid_format` |
| Values are given only for the settings of the file | `request.validation_failed` |
| The rules of a save: structure, components of the catalogue, parameters, references | `request.validation_failed`, with the node of each error |
| The name holds no control character and none that reverses the text, unless `name` replaces it. The description neither | `request.validation_failed` |
| A `personal` parameter has no value, or one reference and nothing else | `request.validation_failed`, with `workflow.invalid_param` |
| The user has connected every service that needs an account | `import.service_missing`, with one error and one `serviceId` per service |

Then the workflow is created by the same code as `POST /v1/workflows`, in one transaction, paused unless
`enabled` is true. Nothing is stored before that, so a refusal leaves nothing behind. When
`engine` cannot be told, the answer is `503` and the workflow is saved: repeating the request with the same
`Idempotency-Key` finishes the work without a second workflow. The key is looked up before the file is read, and
a repetition returns the workflow as it is now, or `404 workflow.not_found` when it was deleted.

With `dryRun: true`, nothing is created. The answer lists the services with what the user has of each
(`connected`, `needs_reauth`, `missing`, `not_needed`) and the settings with their labels. A client shows that
form, then sends the same file with `params`. A dry run does not count the workflows of the user: the real
import can still answer `409 workflow.limit_reached`.

**Where the workflow writes.** Anybody can edit a file and compute its digest again, for example to comment on
their own repository with the subject of each e-mail of whoever imports it. So a file cannot name an account:
the user chooses the repository. A reference is allowed, because an export keeps it, but its value comes from an
earlier step that the author chose. The dry run lists these parameters in `personalParams`, and a client shows
them before the import.

Limits: the request is at most 1 MiB, and the graph follows the limits of a save (100 nodes, 256 KiB).
A file is not limited to 256 KiB, because an indented file can be larger than the graph that it holds.

A setting whose parameter is no longer in the catalogue is ignored: the export lists it, and there is nothing
left to fill in. The dry run does not show it, and a value given for it is refused with `workflow.invalid_param`.
