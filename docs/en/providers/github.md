# GitHub

Code: `server/internal/connector/providers/github/`.

## Components

| Component | Kind | Parameters | Published keys |
| --- | --- | --- | --- |
| `new_issue` | action, polled (60 s, 30 s at least) | `repository` (`owner/name`) | `repository`, `issue_number`, `title`, `body`, `author`, `url`, `created_at` |
| `new_pull_request` | action, polled (60 s, 30 s at least) | `repository` | `repository`, `pull_request_number`, `title`, `body`, `author`, `base`, `head`, `url`, `created_at` |
| `new_commit` | action, polled (60 s, 30 s at least) | `repository`, `branch` (the default one if empty) | `repository`, `sha`, `author`, `message` (first line), `url`, `committed_at` |
| `new_release` | action, polled (60 s, 30 s at least) | `repository` | `repository`, `tag`, `name`, `body`, `prerelease`, `author`, `url`, `published_at` |
| `comment_issue` | reaction | `repository`, `issue_number`, `body` | `comment_id`, `url` |
| `create_issue` | reaction | `repository`, `title` (256 characters at most), `body` (optional) | `issue_number`, `url` |
| `add_label` | reaction | `repository`, `issue_number` (of an issue or a pull request), `label` | `label` |

`issue_number` is text, so that a reaction can take it from `{{ trigger.issue_number }}`. So is
`pull_request_number`, which GitHub also accepts where it asks for an issue number.

## Detection of new issues and pull requests

`connector` reads `GET /repos/{owner}/{repo}/issues?state=all&sort=created&direction=desc`, ten items
a page, with the `ETag` of the previous answer in `If-None-Match`: GitHub answers `304` when nothing
changed, which does not count against the rate limit.

- The cursor keeps the highest number seen: GitHub numbers the issues and pull requests of a
  repository in one increasing sequence. The first poll only notes it: past issues are not replayed.
- The list also holds pull requests, which are left out.
- An event is identified by the `id` of the issue or of the pull request.
- A poll returns ten of them at most and asks to be called again for the rest.
- An answer that is not a list starts nothing: a baseline taken from it would report every past item.

Pull requests are read the same way from `GET /repos/{owner}/{repo}/pulls`, which gives their branches
(`base` and `head`). Drafts are reported when they are opened, not again when they are ready for review.

**Limits:** a poll reads ten pages of ten at most. Past 100 issues and pull requests opened between two polls,
the oldest are skipped. An item deleted or transferred while several pages are being read can make the
poll miss one. A page larger than `CONNECTOR_PROVIDER_MAX_RESPONSE_BYTES` is refused and not
retried.

## Detection of new commits

The cursor holds the last commit seen on the branch. `connector` asks for the head of the branch
(`GET /repos/{owner}/{repo}/commits?per_page=1`, with its `ETag`). When it moved, it compares both commits
(`GET /repos/{owner}/{repo}/compare/{last}...{head}`), which gives every commit that the branch did not
have, the oldest first. A merge therefore reports the commits of the merged branch, even older than the
last one seen, then its own.

- The first poll only notes the head. In a repository without any commit, it notes that, and the first
  commits are reported.
- An event is identified by the repository, the branch and the `sha`.
- `author` is the GitHub account, or the name written in the commit when no account has its address.
- GitHub does not say when a commit was pushed. `committed_at` is the date written in the commit.
- The comparison ends with the changes of the files, which can be very large: they are not read.

**Forced push.** A rebase or an amended commit gives a new `sha` to a commit already reported. After a
forced push, `connector` compares the other way to list the commits that the push removed, and leaves out
each commit with the same author, address and author date as one of them: Git keeps these when it rewrites a
commit. The other commits are reported.

**Limits:**

- When the branch moves by more than 250 commits, the oldest are skipped, by whole pages of fifty. The first
  commits of an empty repository are limited to fifty.
- A forced push is compared with the 250 most recent commits that it removed. A new commit written by the same
  person in the same second as a removed one is taken for it: only a script commits that fast.
- A comparison is read up to 5 MiB. Above, for commits that change very large files, the watch stays where it
  is and reports nothing more.
- When GitHub no longer knows the last commit seen, or finds no common history, the tracking starts again
  at the head of the branch: what was pushed in between is not reported.
- A commit pushed, then removed before the next poll, gives no event.

## Detection of new releases

`connector` reads `GET /repos/{owner}/{repo}/releases`, ten releases a page and five pages, each one with
its own `ETag`. GitHub does not order them by date of publication: a draft written long ago can be published
today, far from the top. The cursor therefore holds the releases already seen, and the date of the last one
published before the watch, which tells an old release that comes up after a deletion from a new one.

- The first poll only notes the releases. An event is identified by the `id` of the release.
- Drafts, which GitHub only shows to who can push, are ignored until they are published. Pre-releases are
  reported, with `prerelease` true.
- `name` is the tag when the release has no name. `body` is the start of the notes, 1,000 characters at most.

**Limits:**

- A release published beyond the fifty that GitHub lists first gives no event.
- GitHub describes every file of a release in the list. When ten releases exceed the 5 MiB that `connector`
  reads, it reads them two by two from then on, so the ten that GitHub lists first.

## Opening an issue

A title made of spaces only is refused when the workflow is saved. The same check runs again with the
values of the references, and a line break in the title becomes a space. The issue is opened in the name of
the connected user. GitHub interprets its text as Markdown: an `@name` that comes from a reference notifies
that person.

## Adding a label

GitHub creates a label that does not exist when it is added to an issue. `connector` therefore looks for it
first (`GET /repos/{owner}/{repo}/labels/{name}`): an unknown label fails the step (`provider.rejected`, status
404) and nothing is created. The case is ignored, and `label` is the name as the repository writes it.

Adding a label that is already there changes nothing, so a retry has no other effect. If someone removed the
label between two attempts, the second one puts it back. The connected account needs the right to label
the issues of the repository; the step fails when GitHub does not list the label among those of the issue.

**Limit:** a label deleted between the check and the addition is created again by GitHub.

## Access

OAuth 2.0 authorization code flow with PKCE, through an OAuth App.

| Scope | Why |
| --- | --- |
| `public_repo` | read public repositories, open issues, comment on them and label them |

It is the narrowest scope that allows an issue, a comment or a label. **Private repositories are not reachable:** they need
`repo`, which also gives full access to their code. `GET /user`, which names the connected account,
needs no scope. An OAuth App was chosen for the MVP; a GitHub App would give finer permissions per
repository.

An organization that restricts OAuth Apps refuses these writes (403) until its owner approves the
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
| `github.labels` | `GET /repos/{owner}/{repo}/labels` | the parent is a repository; `label` of `add_label` proposes them |

Both need no more than `public_repo`. A repository that is not the user's is typed.

## Failures

| GitHub answers | Outcome |
| --- | --- |
| 401 | the token is refreshed and the request sent once more; refused again, or without a refresh token, the connection must be authorized again |
| 429, or 403 for a rate limit | retried after the delay that GitHub gives, one minute without one |
| 5xx, network error | `provider.unavailable`, retried |
| any other status (missing, private or renamed repository, missing branch or label, issues disabled, locked issue) | `provider.rejected`, not retried |

**Limit:** GitHub has no idempotency key for comments nor for issues, so `run_id:node_id` cannot be
honoured. A comment or an issue whose answer was lost, or answered with a 5xx although GitHub had created
it, is created twice when the step is retried.

## Setting up the application

1. On GitHub, Settings, Developer settings, OAuth Apps, create an application.
2. Set the authorization callback URL to the value of `CONNECTOR_OAUTH_REDIRECT_URL`
   (locally `http://localhost:8080/api/v1/oauth/callback`).
3. Copy the client id and a new client secret to `GITHUB_CLIENT_ID` and `GITHUB_CLIENT_SECRET` in
   `server/cmd/connector/.env`.

GitHub Actions refuses secrets whose name starts with `GITHUB_`: a deployment sets these two on the
server, or stores them under another name.
