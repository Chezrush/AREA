# Text

Code: `server/internal/connector/providers/text/`.

Text composes a value inside a workflow. It has no account to connect and calls no third party, so a
chain can be built and demonstrated without any external service.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `compose` | reaction | `text` (up to 10,000 characters) | `value` |

`value` is the text as it was written, once its references are replaced: `Draft reply` stays as it is,
and `About: {{ trigger.title }}` receives the title. A later step reads it with
`{{ node_<id>.value }}`.

## Rules

- A reference to a key that no earlier step publishes is refused when the workflow is saved (422,
  `workflow.invalid_reference`).
- The length of a text that holds references is only known when the workflow runs: past the limit, the
  step then fails with `workflow.invalid_param`.
- An empty text is accepted: `{{ trigger.body }}` is empty for an issue without a description, and the next
  steps still run.
- A replaced value is never read again: a `{{ … }}` that comes from a third party stays plain text.
- The reaction has no side effect, so retrying it is always safe.

## What it does not count for

Text does not count towards the number of services required by the subject (S ≥ 5): it answers no need
of a third-party service. It has no action, so it cannot start a workflow.
