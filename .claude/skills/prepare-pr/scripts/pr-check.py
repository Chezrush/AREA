#!/usr/bin/env python3
"""Collect the facts needed to open a pull request. Read-only: git and local files only.

Usage: python3 .claude/skills/prepare-pr/scripts/pr-check.py [--author LOGIN]
"""
import argparse
import json
import os
import pathlib
import re
import subprocess

TYPES = "feat|fix|refactor|test|docs|chore|ci|build|perf"
SCOPES = "gateway|identity|connector|workflow|engine|platform|proto|api|web|mobile|deploy|ci|doc"
SUBJECT = re.compile(rf"^({TYPES})(\(({SCOPES})\))?!?: \S.*$")
BRANCH = re.compile(rf"^({TYPES})/(\d+|[A-Z]+-\d+[a-z]?|T\d+)-[A-Za-z0-9._-]+$")
ATTRIBUTION = re.compile(r"co-authored-by|generated with|claude|anthropic", re.IGNORECASE)
GENERATED = re.compile(r"(^|/)(pnpm-lock\.yaml|go\.sum|package-lock\.json)$|\.pb\.go$|_pb\.ts$|\.gen\.")
TOOLING = re.compile(r"^(doc/|docs/|\.claude/|\.github/|scripts/)|\.md$|^\.env\.example$|^\.gitignore$")
SIZE_GUIDELINE = 400


def git(*args):
    return subprocess.run(["git", *args], capture_output=True, text=True, check=False).stdout.rstrip("\n")


def changed_files(base, committed):
    """Lines changed per file in the pull request, or in the working tree while nothing is committed yet."""
    files = {}
    revisions = [base, "HEAD"] if committed else [base]
    for line in git("diff", "--numstat", "--no-renames", *revisions).splitlines():
        added, removed, path = line.split("\t", 2)
        files[path] = (int(added) if added != "-" else 0) + (int(removed) if removed != "-" else 0)
    untracked = [] if committed else git("ls-files", "--others", "--exclude-standard").splitlines()
    for path in untracked:
        try:
            files[path] = len(pathlib.Path(path).read_text(encoding="utf-8").splitlines())
        except (OSError, UnicodeDecodeError):
            files[path] = 0
    return files


def owners_of(files):
    """CODEOWNERS owners per file (last matching rule wins). Handles `*`, `/dir/` and `/file`."""
    path = pathlib.Path(".github/CODEOWNERS")
    if not path.exists():
        return {}
    rules = []
    for line in path.read_text(encoding="utf-8").splitlines():
        parts = line.split("#", 1)[0].split()
        if len(parts) > 1:
            rules.append((parts[0], [owner.lstrip("@") for owner in parts[1:]]))
    result = {}
    for name in files:
        for pattern, owners in rules:
            target = pattern.lstrip("/")
            if pattern == "*" or name == target or (target.endswith("/") and name.startswith(target)):
                result[name] = owners
    return result


def scope_of(name):
    server = re.match(r"^server/(?:cmd|internal)/(gateway|identity|connector|workflow|engine|platform)/", name)
    if server:
        return server.group(1)
    for prefix, scope in (
        ("server/proto/", "proto"), ("server/api/", "api"), ("web/", "web"), ("mobile/", "mobile"),
        ("deploy/", "deploy"), ("compose", "deploy"), (".github/", "ci"), ("doc/", "doc"), ("docs/", "doc"),
    ):
        if name.startswith(prefix):
            return scope
    return None


def find_issue(key):
    snapshot = pathlib.Path(".claude/tickets/etat.json")
    if not snapshot.exists():
        return None
    for issue in json.loads(snapshot.read_text(encoding="utf-8")):
        if (key.isdigit() and issue["number"] == int(key)) or issue["title"].startswith(f"[{key}]"):
            return issue
    return None


def names(values):
    return ", ".join(v if isinstance(v, str) else v.get("login") or v.get("name") or v.get("title", "?")
                     for v in values or []) or "none"


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--author", help="GitHub login of the PR author, excluded from the reviewers")
    author = parser.parse_args().author
    root = git("rev-parse", "--show-toplevel")
    os.chdir(root)

    problems = []
    branch = git("rev-parse", "--abbrev-ref", "HEAD")
    base_ref = "origin/main" if git("rev-parse", "--verify", "--quiet", "origin/main") else "main"
    base = git("merge-base", base_ref, "HEAD")
    print(f"branch: {branch}  (base: {base_ref})")
    if branch == "main":
        problems.append("you are on main: create a branch first")

    match = BRANCH.match(branch)
    issue = find_issue(match.group(2)) if match else None
    if not match:
        problems.append("branch name does not follow <type>/<ticket>-<description>")
    if issue:
        milestone = issue.get("milestone")
        milestone = milestone.get("title") if isinstance(milestone, dict) else milestone
        print(f"issue: #{issue['number']} {issue['title']}")
        print(f"  status: {issue.get('status')}  milestone: {milestone}  priority: {issue.get('prio')}")
        print(f"  labels: {names(issue.get('labels'))}")
        print(f"  assignees: {names(issue.get('assignees'))}")
    else:
        problems.append("no issue found for this branch (run sync.sh, or find or create the ticket)")

    behind = git("rev-list", "--count", f"HEAD..{base_ref}")
    if behind not in ("", "0"):
        problems.append(f"branch is {behind} commit(s) behind {base_ref}")

    print("\ncommits:")
    shas = git("rev-list", "--reverse", f"{base_ref}..HEAD").splitlines()
    for sha in shas:
        subject = git("log", "-1", "--format=%s", sha)
        body = git("log", "-1", "--format=%b", sha)
        issues = []
        if not SUBJECT.match(subject):
            issues.append("not Conventional Commits")
        if body.strip():
            issues.append("has a body")
        if ATTRIBUTION.search(subject + body):
            issues.append("mentions an AI tool or co-author")
        print(f"  {sha[:7]} {subject}" + (f"   <-- {', '.join(issues)}" if issues else ""))
        problems += [f"commit {sha[:7]}: {text}" for text in issues]
    if not shas:
        print("  none")
        problems.append(f"no commit ahead of {base_ref}")

    dirty = git("status", "--porcelain").splitlines()
    if dirty:
        problems.append(f"{len(dirty)} uncommitted path(s)")
        print("\nuncommitted:")
        print("\n".join(f"  {line}" for line in dirty))
    if git("rev-parse", "--verify", "--quiet", f"origin/{branch}"):
        unpushed = git("rev-list", "--count", f"origin/{branch}..HEAD")
        if unpushed != "0":
            problems.append(f"{unpushed} commit(s) not pushed")
    else:
        problems.append("branch not pushed to origin")

    files = changed_files(base, bool(shas))
    size = sum(lines for name, lines in files.items() if not GENERATED.search(name))
    print(f"\nfiles: {len(files)}  changed lines (generated excluded): {size}")
    if size > SIZE_GUIDELINE:
        problems.append(f"{size} changed lines, guideline is {SIZE_GUIDELINE}: split or justify in the description")
    code = [name for name in files if not TOOLING.search(name)]
    if "CHANGELOG.md" not in files:
        if code:
            problems.append("CHANGELOG.md not updated although code changed")
        else:
            print("CHANGELOG.md untouched: documentation/tooling only, label skip-changelog applies")
    if any(re.search(r"(^|/)\.env(\.|$)", name) and not name.endswith(".env.example") for name in files):
        problems.append("an environment file is part of the change")

    scopes = {scope_of(name) for name in files if name != "CHANGELOG.md"}
    scope = scopes.pop() if len(scopes) == 1 else None
    kind = match.group(1) if match else "<type>"
    print(f"suggested title: {kind}{f'({scope})' if scope else ''}: <summary in English>")

    reviewers = {}
    for owners in owners_of(files).values():
        key = tuple(o for o in owners if o != author)
        reviewers[key] = reviewers.get(key, 0) + 1
    if reviewers:
        print("code owners (one approval per group):")
        for group, count in sorted(reviewers.items(), key=lambda item: -item[1]):
            print(f"  {' or '.join(group) or 'NOBODY'}  ({count} file(s))")

    print("\nto fix before opening the pull request:")
    print("\n".join(f"  - {text}" for text in problems) if problems else "  nothing")


if __name__ == "__main__":
    main()
