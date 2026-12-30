# Twitch

Code: `server/internal/connector/providers/twitch/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `stream_online` | action, polled (60 s, 30 s at least) | none | `channel`, `channel_login`, `title`, `game`, `url`, `started_at` |
| `new_follower` | action, polled (60 s, 30 s at least) | none | `follower`, `follower_login`, `followed_at` |
| `send_chat_message` | reaction | `channel` (the name in the address of the channel), `message` (500 characters at most) | `message_id` |
| `update_channel` | reaction | `title` (140 characters at most), `category` (its exact name, unchanged if empty) | `title`, `category`, `url` |

`channel` is the display name, `channel_login` the name used in the address of the channel.

## Detection of a channel that goes live

`connector` reads the live streams of the channels that the user follows (`GET /streams/followed`), a
hundred a page. The cursor holds the ids of the streams that were live at the previous poll, and a
stream whose id is new gives one event. The first poll only notes them: a stream already live is not
reported. The cursor also keeps when that first poll was made, and a stream that started before it is
never reported, even if one answer of Twitch misses it and the next one lists it again. When this happens
to a stream already reported, `engine` drops the second event: its external id is the id of the stream.

**Limits:**

- Twitch only looks at the first 2,000 channels that the user follows.
- Following a channel that is already live gives an event at the next poll, if its stream started after
  the first poll of the action.
- A stream that starts and ends between two polls is not seen.
- The title and the category are those of the first poll that sees the stream.

## Detection of a new follower

`connector` reads the followers of the channel of the user (`GET /channels/followers`), most recent
first. The cursor keeps when the newest follow seen was made, and who followed in that second. The first
poll only notes it: the existing followers are not replayed. Someone who leaves and follows again is a
new event.

Without the scope `moderator:read:followers`, Twitch does not refuse the request: it answers 200 with an
empty list and the total. The poll therefore checks the scopes of the token first, and an empty list with
a total above zero is an unreadable answer: it never becomes the starting point.

**Limits:** a poll reads five pages at most, so past 500 follows made between two polls the oldest are
skipped. Someone who leaves while several pages are being read can make the poll miss one.

## Messages in a chat

The message is posted by the connected user, with their rights in that chat (`POST /chat/messages`).
Twitch can accept the request and still drop the message (`is_sent` is false): a ban, a chat reserved to
the followers or the subscribers, AutoMod. The step then fails (`provider.rejected`). `connector` keeps
the code that Twitch gives on its error, but neither its logs nor the history show it yet. In slow mode
the message is retried after 120 s, the longest wait that a chat can ask for.

**Limits:**

- Twitch has no idempotency key. A message whose answer was lost, or answered with a 5xx although Twitch
  had posted it, is posted twice when it is retried. Within 30 seconds Twitch drops the second one
  (`msg_duplicate`), and the step fails although the first one is there.
- Twitch takes 20 messages per 30 seconds from an account, and one per second in a channel; 100 per 30
  seconds where the account is the broadcaster, a moderator or a VIP. Past the limit, it ignores the
  messages of the account for an hour, except where it has one of these roles. `connector` does not count
  the messages: a workflow that is started very often can reach this limit.
- During a Shared Chat session, the message goes to every channel of the session. Twitch does not let an
  application change this for a message sent in the name of a user.

## Title and category of the channel

The category is asked for by its exact name (`GET /games`), then searched (`GET /search/categories`) for a
name written in another case. Only one whose whole name matches is accepted. An unknown one is refused (`workflow.invalid_param`) when the step runs,
before anything changes: saving a workflow does not call Twitch. The title and the category then change
in one request (`PATCH /channels`). Repeating it leaves the same channel, so a retry is safe. The title
also changes when the channel is not live: it is then the one of the next stream.

## Access

OAuth 2.0 authorization code flow with a client secret, sent in the body of the token request. PKCE is
not used: Twitch documents it only for the applications that cannot keep a secret. The single-use
`state` bound to the session protects the flow.

| Scope | Why |
| --- | --- |
| `user:read:follows` | see which followed channels are live |
| `moderator:read:followers` | read who follows the channel of the user; without it Twitch only gives their number |
| `user:write:chat` | post in a chat in the name of the user |
| `channel:manage:broadcast` | change the title and the category of the channel of the user |

Each scope serves a component above. Twitch warns that it can suspend an application that asks for more
than it uses. Naming the connected account needs no scope.

**Validation of the tokens.** Twitch requires an application that keeps tokens to validate them when it
starts and every hour (`GET https://id.twitch.tv/oauth2/validate`), and audits it. `connector` validates
the token before every poll and every reaction, so far more often than once an hour for a connection
used by an enabled action. The answer also gives the client id and the user id that every request of the
API needs, and the scopes that the user granted. **Limit:** a connection that nothing uses is not validated until its next use.

An access token lasts a few hours (`expires_in`) and is refreshed before it expires. The refresh token has no
expiry for an application with a secret; it stops working when the user changes their password or
disconnects the application.

## Failures

| Twitch answers | Outcome |
| --- | --- |
| 401 (revoked or expired token), a token without the scope that the component needs, or a refresh refused with `Invalid refresh token` or 401 | the connection must be authorized again |
| 429 | retried once the bucket is full again (`Ratelimit-Reset`), or after 30 s |
| 5xx, network error, unreadable answer | `provider.unavailable`, retried |
| any other status | `provider.rejected`, not retried |

The API gives each user a bucket of points refilled every minute; a request costs one point.

## Disconnection

The product deletes its tokens and pauses the workflows that use the service.

**Limit:** the product does not ask Twitch to revoke the token. The user can remove the access in the settings of
their Twitch account, under "Connections".

## Setting up the application

This is done once by hand in the [Twitch Developer Console](https://dev.twitch.tv/console); nothing in
the repository does it. The account that owns the application needs two-factor authentication.

1. Under *Applications*, register an application. Its name must be unique on Twitch, and users see it.
2. Set the *OAuth Redirect URL* to the value of `CONNECTOR_OAUTH_REDIRECT_URL` (locally
   `http://localhost:8080/api/v1/oauth/callback`), and add the one of each deployed server. The web
   and the mobile clients share it: the provider always answers to the server.
3. Choose a category and the client type *Confidential*: a public application has no secret.
4. Copy the client id and a new secret to `TWITCH_CLIENT_ID` and `TWITCH_CLIENT_SECRET` in
   `server/cmd/connector/.env`. A new secret cancels the previous one at once.

The scopes are not declared in the console: they are asked for when a user connects.
