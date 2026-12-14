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
2. In the browser console, connect each service: run this with `'github'`, accept, then again with
   `'discord'` and pick the channel that receives the messages.

```js
fetch('/api/v1/connections',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({serviceId:'github'})}).then(r=>r.json()).then(j=>location.assign(j.authorizationUrl))
```

## Create the workflow

The web client has no builder yet: the workflow is created through the API. Replace
`OWNER/REPOSITORY`, then run in the console. The answer has the status `201`.

```js
(async()=>{const r=(id,serviceId,componentId,params)=>({id,kind:'reaction',serviceId,componentId,params});
const res=await fetch('/api/v1/workflows',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({name:'Demo MVP',graph:{nodes:[
{id:'trigger',kind:'trigger',serviceId:'github',componentId:'new_issue',params:{repository:'OWNER/REPOSITORY'}},
{id:'check',kind:'condition',condition:{value:'{{ trigger.title }}',operator:'contains',compareTo:'bug'}},
r('alert','discord','send_message',{mention_here:true,message:'Bug: {{ trigger.title }} {{ trigger.url }}'}),
r('reply','github','comment_issue',{repository:'{{ trigger.repository }}',issue_number:'{{ trigger.issue_number }}',body:'Bug received, the team is notified.'}),
r('info','discord','send_message',{message:'New issue: {{ trigger.title }} {{ trigger.url }}'})],
edges:[{from:'trigger',to:'check',branch:'next'},{from:'check',to:'alert',branch:'true'},{from:'alert',to:'reply',branch:'next'},{from:'check',to:'info',branch:'false'}]}})});
console.log(res.status,await res.json())})()
```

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
