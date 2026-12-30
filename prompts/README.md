# Prompts

Every instruction that AREA sends to a model is a file of this folder, never a text in the source code.
`connector` reads them when it starts, from `CONNECTOR_AI_PROMPTS_DIR`. The reaction that uses them is
described in [docs/en/providers/ai.md](../docs/en/providers/ai.md).

## One file per version

`prompts/<name>/<version>.yaml`, for example `prompts/sort_messages/v2.yaml`:

| Key | Content |
| --- | --- |
| `id` | the version, `v1`, `v2`…, the same as the file name |
| `date` | the day the version was written, `YYYY-MM-DD` |
| `categories` | the answers that are accepted; any other one fails the step |
| `text` | the instruction, sent as it is |

A file with a missing or unknown key stops `connector` at start-up, with its name in the error.

The deterministic implementation reads its rules in `text`: the lines `- <category>: word, word`, in
order. The last rule takes every message that no other one takes.

## A published version never changes

Once a version is merged into `main`, **its file is neither edited nor deleted**. Saved workflows name
it: without the file, their next run fails, and an edited one changes their result without a trace.
A correction, however small, is a new version.
