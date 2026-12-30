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

## Compare two versions

```bash
make prompt-compare A=v1 B=v2                      # NAME=<prompt>, sort_messages by default
```

It runs both versions on the messages of `prompts/<name>/inputs/messages.yaml` through the `classify`
reaction, and prints the accuracy of each one side by side, then every answer. Accuracy is the share of
the messages that get the category written in `expected`. The deterministic model needs no network and
always gives the same result. An unknown version stops the command with an error that names it.

Write `expected` as a person would, before looking at the answers, and keep the messages that every
version gets wrong: without them, the measure says nothing. Never copy a real message, the repository is
public. Every prompt has at least ten messages; adding one changes the accuracy, so compare again.

## A published version never changes

Once a version is merged into `main`, **its file is neither edited nor deleted**. Saved workflows name
it: without the file, their next run fails, and an edited one changes their result without a trace.
A correction, however small, is a new version.
