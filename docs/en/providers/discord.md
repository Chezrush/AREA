# Discord

Code: `server/internal/connector/providers/discord/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `send_message` | reaction | `message` (1 to 2000 characters), `mention_here` (boolean, false by default) | `message_id`, `channel_id` |

The message length is checked again once the references are substituted: a longer result fails the
step.

The text of the message never notifies anyone, so that a substituted value written by a stranger,
such as an issue title, cannot ping: mentions are disabled (`allowed_mentions`). With `mention_here: true`,
`@here ` is put before the message and notifies the members who are online. It is a boolean so that no `{{ }}` reference, hence no third-party data, can switch it on. Discord then allows
`@everyone` and `@here` alike, so every `@` of the message is first followed by a zero-width space (an
address holding `@` is altered), and user and role mentions stay disabled. A message cut to 2000
characters loses its end. If `@here` shows without notifying, check that the channel lets
`@everyone` use "Mention @everyone, @here and All Roles".

## Access

OAuth 2.0 authorization code flow with PKCE. The user picks a server and a channel on the consent
screen of Discord, which creates an incoming webhook there.

| Scope | Why |
| --- | --- |
| `webhook.incoming` | creates the webhook of the chosen channel; its URL comes with the token answer |
| `identify` | names the connected account in the list of services (`GET /users/@me`) |

**Choice: a user authorization and a webhook, no bot.** The only component writes to one channel. A
webhook does that without adding a bot to the server, without a bot token shared by every user of the
product, and without access to any message. The cost: one channel per connection (connecting again
replaces it), and no action that reads Discord. Reading messages or following members would need a
bot token.

**Limit:** the product deletes a webhook only when the user disconnects Discord. After connecting again,
or once the account is deleted, the previous one still exists in the channel until the user removes it (Server Settings,
Integrations).

The webhook URL lets anyone who holds it post in the channel. `connector` stores it encrypted, as the
tokens; it is never logged nor returned to a client, and only a webhook of `discord.com` or
`discordapp.com` is accepted.

## Disconnection

The webhook is deleted with `DELETE /webhooks/{id}/{token}`
([webhooks](https://discord.com/developers/docs/resources/webhook#delete-webhook-with-token)), and the
tokens are revoked with `POST /oauth2/token/revoke`
([OAuth2](https://discord.com/developers/docs/topics/oauth2)): one of them revokes both. The two
requests are sent together, so that one that fails or hangs does not stop the other.

## Lists of choices

**Not offered: the servers and the channels.** Listing the servers needs the scope `guilds`, and the
channels of a server are read by a bot, which the product does not have. The channel is chosen on the
consent screen of Discord, not in a workflow.

## Failures

| Discord answers | Outcome |
| --- | --- |
| 401 or 404 (webhook deleted) | the message is sent once more after a refresh, like for every provider; refused again, the connection must be authorized again |
| 429 | retried after the delay that Discord gives |
| 5xx, network error | `provider.unavailable`, retried |
| any other status | `provider.rejected`, not retried |

**Limit:** Discord has no idempotency key for webhooks. A message whose answer was lost, or answered
with a 5xx although Discord had posted it, is posted twice when it is retried.

## Setting up the application

1. In the [Discord Developer Portal](https://discord.com/developers/applications), create an
   application.
2. Under OAuth2, add the redirect URI: the value of `CONNECTOR_OAUTH_REDIRECT_URL`
   (locally `http://localhost:8080/api/v1/oauth/callback`).
3. Copy the client id and the client secret to `DISCORD_CLIENT_ID` and `DISCORD_CLIENT_SECRET` in
   `server/cmd/connector/.env`.

No bot and no privileged intent are needed.
