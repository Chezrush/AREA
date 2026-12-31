# The official templates of the Store

French translation: [official-templates.md](../../fr/server/official-templates.md).

A template is a workflow ready to install: the user connects the services it needs, fills in a few settings and
gets their own workflow. The Store screens of the web and mobile clients read them from the API.

- Files: [`server/templates/`](../../../server/templates), one JSON file per template, embedded in `workflow`.
- `GET /v1/store/templates`: list and search. `GET /v1/store/templates/{slug}`: one template with what the user
  has of each service and what they have to fill in.
- `GET /og/templates/{slug}.png`: the picture of a link to the template ([ADR 0029](../adr/0029-share-images.md)),
  drawn from its name, its summary, its colour and its services. Nothing to add for a new template.

## The file

The name of the file is the slug of the template (`share-your-sound.json`). An unknown field, a missing
language or a text that is too long stops `workflow` at start-up.

| Field | Content |
|---|---|
| `version`, `updatedAt` | Raise the version and set the day at each change |
| `category` | `dev`, `streaming`, `music` or `organization` |
| `color` | A color token: `mandarine`, `curacao`, `litchi`, `pistache`, `grenadine`, `orgeat` or `cassis` |
| `featured` | `true` to show it first. Absent otherwise |
| `name` (100 characters), `summary` (280), `description` (2000) | `{ "en", "fr" }` |
| `steps` | The title of each node, by node id |
| `settings` | What the user fills in: `nodeId`, `param`, `label`, and either a `suggestion` in both languages or an `example` |
| `graph` | The graph of a [workflow file](area-file-format.md). A parameter that is a setting has no value in it |

A `suggestion` is a value that works as it is, such as the text of a message. An `example` shows the shape of a
value that only the user knows, such as the name of a repository. Every parameter marked `personal` in the
manifest of its service has to be a setting: the test below checks it.

A condition compares texts as they are: `contains` with `bug` does not match `Bug`. A template that uses one says
so in its summary, its description and the title of the step.

## Adding a template

1. Write the file with the actions and the reactions of the catalogue.
2. Run `make -C server test`. `TestEveryOfficialTemplateIsAValidWorkflow` saves each template in each language
   through the public API, with the real validation and the real catalogue.

The same test fails when a change of a manifest breaks a template, so it is caught before it is merged.
`workflow` does not check the components at start-up: it would need `connector`, which may be down at that
time, and a template must not stop the workflows of the users.

## Publishing and featuring

A template of a release is published. The table `workflow.template_listings` changes that without a release: a
row gives the `published` and `featured` of a slug, and wins over the file. No API writes it yet: the back
office will (#463). Until then, with the role `workflow`:

```sql
INSERT INTO template_listings (id, slug, published, featured) VALUES (uuidv7(), 'your-anthem', false, false);
```

An unpublished template leaves the list, and answers `404 store.not_found`. The workflows that were made from
it are not affected: they are ordinary workflows.

## Installing

`POST /v1/store/templates/{slug}/install` takes `{ "params", "language", "name", "enabled" }` and creates an
ordinary workflow with the code of an [import](area-file-format.md): the rules of a save, then the services,
then the creation, paused unless `enabled` is true. A refusal creates nothing. With an
`Idempotency-Key`, a repetition returns the workflow as it is now, even if the template changed or left the
Store since, or `404 workflow.not_found` when the workflow was deleted.

- `language` (`en` by default) chooses the name, the description (the summary of the template) and the
  suggestions.
- A setting left out takes its suggestion. A setting sent empty stays empty: when it is required, the answer is
  `validation.required` with its node and its field.
- A service that is not connected gives `422 store.service_missing`, with one error and one `serviceId` per
  service.
- A user has one account per service, so there is no account to choose.
- A later version of the template does not change the workflows already installed.

## Search

`q` is looked for in the name and in the summary, in both languages. The case, the accents and the shape of
an apostrophe do not count: `like` finds `liké`, and `l'heure` finds `l’heure`. The templates are searched in memory: they are a few dozen files, already loaded.
`category` and `serviceId` narrow the list. The featured templates come first, then the slugs in order.
