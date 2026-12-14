# MVP demo: a GitHub issue, a condition, two reactions

One workflow, run end to end with no client open:

```text
GitHub: new issue
  └─ condition: the title contains "bug"
       ├─ true  → Discord: message with @here → GitHub: comment on the issue
       └─ false → Discord: plain message
```

## Before the demo

1. Set the stack up as in the [README](../../README.md#installation-et-lancement), with a
   `server/cmd/connector/.env` and a `server/cmd/engine/.env` copied from their `.env.example`.
2. Create the OAuth applications of [GitHub](../providers/github.md) and
   [Discord](../providers/discord.md), put their client ids and secrets in
   `server/cmd/connector/.env`, and register the redirect URI
   `http://127.0.0.1:8080/api/v1/oauth/callback` on both.
3. In the same file, set `CONNECTOR_OAUTH_REDIRECT_URL` to that URI.
4. In `server/cmd/engine/.env`, set `ENGINE_POLL_INTERVAL=15s` (the default is one minute).
5. Have a **public** GitHub repository kept for tests: the connection cannot read a private one.
6. Start the stack: `docker compose up --build`.

## Prepare the account

Use <http://127.0.0.1:8080> throughout, not `localhost`: the session cookie belongs to one address.

1. Register on `/register`, open the message in Mailpit (<http://localhost:8025>), confirm, log in.
2. On `/services`, connect GitHub and accept, then connect Discord and pick the channel that receives
   the messages.

## Create the workflow

Open `/workflows/new` and fill in the steps below, with your own repository in place of
`OWNER/REPOSITORY`. Remove "Reaction 1" first: every reaction of this workflow is in a branch.

| Step | What to choose | Fields |
| --- | --- | --- |
| Workflow name | | `Demo MVP` |
| Trigger | GitHub: An issue is opened in a repository | Repository: `OWNER/REPOSITORY` |
| Condition ("Add a condition") | Trigger · title, contains | Value to compare to: `bug` |
| If yes: reaction 1 | Discord: Send a message to the connected channel | Message: `Bug: {{ trigger.title }} {{ trigger.url }}`, and tick "Ping @here" |
| If yes: reaction 2 | GitHub: Comment on an issue | Repository: `{{ trigger.repository }}`, issue number: `{{ trigger.issue_number }}`, comment: `Bug received, the team is notified.` |
| If no: reaction 1 | Discord: Send a message to the connected channel | Message: `New issue: {{ trigger.title }} {{ trigger.url }}` |

Press "Save": the list of workflows opens and says that the workflow is saved and enabled.

## Run it

Wait 30 seconds: the first poll only records the issues that already exist. Then open two issues.

| Title of the issue | Expected within 30 seconds |
| --- | --- |
| `bug: the demo` | a Discord message with `@here`, then the comment on the issue |
| `question` | a plain Discord message, no comment |

The steps of the last runs, as recorded by `engine` (the API does not serve the history yet):

```bash
docker compose exec -T postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "select node_id, status, finished_at from engine.run_steps order by created_at desc limit 8"'
```

## If nothing happens

`docker compose logs connector engine-worker --since 2m`. A `poll refused` warning means that GitHub
does not let the connection read the repository: it is private or misspelled.
