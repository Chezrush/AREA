# Spotify

Code: `server/internal/connector/providers/spotify/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `saved_track` | action, polled (60 s, 30 s at least) | none | `track_uri`, `track_name`, `artist_name`, `track_url`, `added_at` |
| `playing_track` | action, polled (10 s, 5 s at least) | `track` (link, URI or id) | `title`, `artists`, `url`, `track_uri` |
| `add_to_playlist` | reaction | `playlist` (link, URI or id), `track_uri` (`spotify:track:…`) | `snapshot_id` |

None of these components needs a Premium account of the connected user (the owner of the application does,
see below). Components that drive the player, such as adding to the queue, were left out: Spotify
reserves them to Premium users.

## Detection of liked songs

`connector` reads `GET /me/tracks`, fifty tracks a page. The cursor keeps when the newest track seen
was saved, and which tracks share that second. The first poll only notes it: the existing library is
not replayed. A track removed and saved again is a new event.

**Limits:** a poll reads five pages at most, so past 250 tracks saved between two polls the oldest
are skipped. A track removed while several pages are being read can make the poll miss one. The
poll counts on Spotify listing the newest first, which its reference does not state.

## Detection of a track being played

`connector` reads `GET /me/player/currently-playing`, which answers `204` when nothing plays. One event
is given when the track is first seen playing; none while it stays the current one, so neither a pause
nor its resume. It counts again once another track was seen, or when it comes back from the start
after nothing played. A track already there on the first poll gives no event: play another one, then
the wanted one.

**Limits:**

- `engine` polls every `ENGINE_POLL_INTERVAL` (1 minute by default), not at the interval above. A
  listening shorter than that can be missed: set it to `10s` for this action.
- A track played on repeat gives one event. A private session shows as nothing playing.
- After nothing played, a new listening first seen further into the track than the previous one was is
  taken for a resume and gives no event.
- Spotify no longer says when it plays another release of the same song (`linked_from`): the link
  must be the one of the release that is played.

## Access

OAuth 2.0 authorization code flow with a client secret. PKCE is not used: Spotify documents that a
token obtained with PKCE is refreshed with the client id alone, while `connector` authenticates with
the secret. The single-use `state` bound to the session protects the flow.

| Scope | Why |
| --- | --- |
| `user-library-read` | read the liked songs |
| `user-read-currently-playing` | see the track being played |
| `playlist-modify-private` | add a track to a private playlist |
| `playlist-modify-public` | add a track to a public playlist |

`GET /me`, which names the connected account, needs no scope. A refresh token lasts six months from
the authorization: the connection must then be authorized again.

## Disconnection

**Limit:** Spotify documents no endpoint that revokes a token. The product deletes its tokens and cannot
use the account any more, but the application stays listed at <https://www.spotify.com/account/apps/>,
where the user can remove its access.

## Lists of choices

**Not offered: the playlists.** Spotify requires `playlist-read-private` for `GET /me/playlists`
([scopes](https://developer.spotify.com/documentation/web-api/concepts/scopes)), which the product does
not ask for: adding it would make every connected user connect again. The playlist is given by its link,
its URI or its id.

## Failures

| Spotify answers | Outcome |
| --- | --- |
| 401 | the token is refreshed and the request sent once more; refused again, or without a refresh token, the connection must be authorized again |
| 429 | retried after `Retry-After`; not retried when the quota is used up |
| 5xx, network error | `provider.unavailable`, retried |
| any other status (unknown playlist, playlist of someone else, user not registered) | `provider.rejected`, not retried |

**Limit:** Spotify has no idempotency key. A track whose answer was lost, or answered with a 5xx
although Spotify had added it, is added twice when it is retried.

## Setting up the application

Spotify gives a new application its development mode, now called the Personal tier:

- **the owner of the application needs Spotify Premium**;
- only the owner and **five other users**, added under User Management, can use it. Anyone else
  passes the consent screen, then gets `403` and the connection fails.

1. In the [Spotify Developer Dashboard](https://developer.spotify.com/dashboard), create an
   application with the Web API.
2. Add the redirect URI: the value of `CONNECTOR_OAUTH_REDIRECT_URL`. Over plain HTTP, Spotify
   accepts only a loopback IP with its port, `http://127.0.0.1:8080/api/v1/oauth/callback`, never
   `localhost`. A deployed server needs HTTPS.
3. Set that same value in `server/cmd/connector/.env`, and use the web client on
   `http://127.0.0.1:8080` with Chrome or Firefox: the session cookie of `localhost` is not sent to
   `127.0.0.1`. The confirmation link of a new account leads to `localhost`: log in on `127.0.0.1`
   afterwards.
4. Copy the client id and the client secret to `SPOTIFY_CLIENT_ID` and `SPOTIFY_CLIENT_SECRET` in
   the same file.
5. Under User Management, add the Spotify account of each tester.
