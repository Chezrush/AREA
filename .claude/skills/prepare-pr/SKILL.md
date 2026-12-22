---
name: prepare-pr
description: Prepare a pull request for the AREA project (Chezrush/AREA) - checks the branch and commits, writes a Conventional Commits title and a short description from the repository template, and lists every field to fill (reviewer, assignee, labels, milestone, Project, linked issue). Use whenever a pull request is due or mentioned - "fais la PR", "il me faut une PR", "description de PR", "j'ai fini", "je pousse", "prêt à merger" - and when a ticket's work is complete. Also use to verify a pull request once it is open. git commit and push are left to the user unless their local instructions allow them.
argument-hint: "[issue number or ticket id]"
---

# Prepare a pull request

Talk to the user in their language. The title, the description and everything sent to GitHub are in English.

- By default, never run `git commit` or `git push`: give the commands, the user runs them. A user may allow them in `CLAUDE.local.md`; follow what it says, and in any case show the files, the messages and the push target before running anything.
- By default, the user opens and configures the pull request on the GitHub website.
- The `gh` rules of the `tickets` skill apply: announce every read, show every write, wait for an explicit "ok".

No mention of an AI tool in the title, the description or the commits.

## 1. Check

Refresh the ticket snapshot if it is missing or old (announce it), then run the check, with the author's GitHub login:

```bash
bash .claude/skills/tickets/scripts/sync.sh
python3 .claude/skills/prepare-pr/scripts/pr-check.py --author <login>
```

Then read the diff itself. The script does not see secrets, personal data (the repository is public), broken links or dead code.

## 2. Fix what blocks

Deal with "to fix before opening the pull request" first, and stop here if something remains for the user to do:

- uncommitted work: give the exact `git add <paths>` and `git commit -m "type(scope): summary"`, one commit per coherent change, no body, no footer;
- not pushed: `git push -u origin <branch>`;
- over 400 lines: propose how to split; if it cannot be split, one line in the description says why;
- missing `CHANGELOG.md` entry: write it, in the same pull request.

## 3. Give the card

Always in this order and this shape, so it can be copied field by field.

**Title** - `type(scope): summary`, lower case, imperative, no final period, 72 characters at most. With squash and merge it becomes the commit on `main`. Types and scopes: `docs/en/CODE_CONTRACT.md` § 5. Omit the scope when several zones are touched.

**Description** - one code block, following `.github/pull_request_template.md` with all its sections, headings and checklist lines. Only the "Description" part is free text, and it stays short:

```markdown
## Description

<one sentence: what this changes and why>

- <the change a reviewer must know>
- <3 to 5 bullets in all, decisions and breaking points first, no file list>

**Check it:** <one command or one thing to look at, and the expected result>

Closes #<N>
```

At most 12 lines up to `Closes`. Use `Part of #<N>` when the pull request does not finish the issue. Then the template's "Type of change", "Tracking" and "Quality" sections: tick a box only with proof (a command run and seen to pass, a file read); for a box that does not apply, tick it and append `n/a`; leave the others unticked and say which.

**Fields to fill** - a table with the real values:

| Field | Where the value comes from |
| --- | --- |
| Base ← branch | `main` ← current branch |
| Reviewers | code owners printed by the check, without the author |
| Assignee | the author |
| Labels | the issue's `type:*`, `area:*`, `svc:*`, `catalogue:*`; `skip-changelog` only for documentation or tooling |
| Milestone | the issue's milestone |
| Project | Area Main (n° 19), for the pull request |
| Linked issue | `#N`, to move to `In review` |
| Merge | squash and merge; commit title = PR title; empty the extended description |

A field with no value is said to be missing, with how to set it. Never invent one.

## 4. Open it

Write the description to a file the user can copy from (`.claude/tickets/reports/`), and give `https://github.com/Chezrush/AREA/compare/main...<branch>?expand=1` with the card. Remind them to choose "Create draft pull request" if the work is not finished, and to set `Status` = `In review` on the issue and the pull request (or ask you to). `gh pr create` is an alternative only if the user asks for it and their local instructions do not forbid it.

**Mandatory:** with the card, always give the one-line command, in its own code block, that the user pastes into Claude Code to copy the description to the clipboard. The leading `!` runs it in the session. The file holds the description only, so nothing else is copied. Pick the line for the user's system, with the real path from the repository root:

```text
! pbcopy < <file>                       # macOS
! wl-copy < <file>                      # Linux, Wayland
! xclip -selection clipboard < <file>   # Linux, X11
! clip.exe < <file>                     # Windows (WSL)
```

Give it again each time the description changes.

## 5. Verify once it is open

When the user says it is open, announce the read, then:

```bash
gh pr view <number> -R Chezrush/AREA --json title,body,baseRefName,headRefName,isDraft,assignees,reviewRequests,labels,milestone,projectItems,closingIssuesReferences,mergeable,statusCheckRollup
```

Report a table `field -> expected -> found`, only what is wrong or missing first: title, base, linked issue, reviewers, assignee, labels, milestone, Project and status, template boxes, no AI mention, checks, conflicts. The user fixes it on the website.

## 6. After the merge

Check the issue is closed and `Done`, then run `sprint-sync` to tick the "Definition of done" boxes the green checks prove.
