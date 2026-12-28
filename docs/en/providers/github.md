# GitHub

Code: `server/internal/connector/providers/github/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `new_issue` | action, polled (60 s, 30 s at least) | `repository` (`owner/name`) | `repository`, `issue_number`, `title`, `body`, `author`, `url`, `created_at` |
| `comment_issue` | reaction | `repository`, `issue_number`, `body` | `comment_id`, `url` |

`issue_number` is text, so that a reaction can take it from `{{ trigger.issue_number }}`.

## Detection of new issues

`connector` reads `GET /repos/{owner}/{repo}/issues?state=all&sort=created&direction=desc`, ten items
a page, with the `ETag` of the previous answer in `If-None-Match`: GitHub answers `304` when nothing
changed, which does not count against the rate limit.

- The cursor keeps the highest number seen: GitHub numbers the issues and pull requests of a
  repository in one increasing sequence. The first poll only notes it: past issues are not replayed.
- The list also holds pull requests, which are left out.
- An event is identified by the `id` of the issue.
- A poll returns ten issues at most and asks to be called again for the rest.

**Limits:** a poll reads ten pages at most. Past 100 issues and pull requests opened between two polls,
the oldest are skipped. An item deleted or transferred while several pages are being read can make the
poll miss one issue. A page larger than `CONNECTOR_PROVIDER_MAX_RESPONSE_BYTES` is refused and not
retried.

## Access

OAuth 2.0 authorization code flow with PKCE, through an OAuth App.

| Scope | Why |
| --- | --- |
| `public_repo` | comment on the issues of public repositories |

It is the narrowest scope that allows a comment. **Private repositories are not reachable:** they need
`repo`, which also gives full access to their code. `GET /user`, which names the connected account,
needs no scope. An OAuth App was chosen for the MVP; a GitHub App would give finer permissions per
repository.

An organization that restricts OAuth Apps refuses the comment (403) until its owner approves the
application.

The tokens of an OAuth App do not expire unless the application opts in; GitHub announces that
applications registered from 5 January 2027 will only get expiring tokens. GitHub also revokes a token
left unused for a year, and keeps ten tokens at most per user, application and scope: authorizing
again beyond that revokes the oldest one. A revoked token is found when GitHub refuses it (401): the
connection must then be authorized again.

## Disconnection

The token is deleted at GitHub with `DELETE /applications/{client_id}/token`
([OAuth authorizations](https://docs.github.com/en/rest/apps/oauth-applications)).

**Choice: the token, not the grant.** `DELETE /applications/{client_id}/grant` would also withdraw the
tokens of another account of the product connected to the same GitHub account. The cost: the application
stays listed in the GitHub settings (Applications, Authorized OAuth Apps), where the user can remove it.

## Lists of choices

| Source | Endpoint | Notes |
| --- | --- | --- |
| `github.repositories` | `GET /user/repos` | the public repositories of the user, those they collaborate on and those of their organizations, last pushed first, without the archived and disabled ones and those with issues turned off; `repository` proposes them |
| `github.labels` | `GET /repos/{owner}/{repo}/labels` | the parent is a repository; no component has a label parameter yet |

Both need no more than `public_repo`. A repository that is not the user's is typed.

## Failures

| GitHub answers | Outcome |
| --- | --- |
| 401 | the token is refreshed and the request sent once more; refused again, or without a refresh token, the connection must be authorized again |
| 429, or 403 for a rate limit | retried after the delay that GitHub gives, one minute without one |
| 5xx, network error | `provider.unavailable`, retried |
| any other status (missing or renamed repository, issues disabled, locked issue) | `provider.rejected`, not retried |

**Limit:** GitHub has no idempotency key for comments, so `run_id:node_id` cannot be honoured. A
comment whose answer was lost, or answered with a 5xx although GitHub had posted it, is posted twice
when it is retried.

## Setting up the application

1. On GitHub, Settings, Developer settings, OAuth Apps, create an application.
2. Set the authorization callback URL to the value of `CONNECTOR_OAUTH_REDIRECT_URL`
   (locally `http://localhost:8080/api/v1/oauth/callback`).
3. Copy the client id and a new client secret to `GITHUB_CLIENT_ID` and `GITHUB_CLIENT_SECRET` in
   `server/cmd/connector/.env`.

GitHub Actions refuses secrets whose name starts with `GITHUB_`: a deployment sets these two on the
server, or stores them under another name.
