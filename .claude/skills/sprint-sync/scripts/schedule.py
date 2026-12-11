#!/usr/bin/env python3
"""Propose new start and target dates from the local board snapshot. Read-only.

Reads .claude/tickets/etat.json (written by the tickets skill's sync.sh) and schedules the open
tickets of a milestone: one person-day per assignee per calendar day, blockers first, then work
already in progress, then priority. Remaining work is the estimate minus the share of ticked boxes.
Nothing is written anywhere.

Usage: python3 .claude/skills/sprint-sync/scripts/schedule.py [--all] [--today YYYY-MM-DD]
"""
import argparse
import datetime as dt
import json
import math
import re
from pathlib import Path

WORK_SECTIONS = ("to do", "acceptance criteria", "additional acceptance criteria", "critères d'acceptation")


def ticked_share(body):
    """Share of ticked boxes in the sections that describe the work."""
    done = total = 0
    in_work = False
    for line in body.splitlines():
        text = line.strip()
        lower = text.lower().rstrip(": ")
        if text.startswith("#") or lower in WORK_SECTIONS:
            in_work = lower.lstrip("# ") in WORK_SECTIONS
        elif in_work and re.match(r"- \[[ xX]\]", text):
            total += 1
            done += text[3] in "xX"
    return done / total if total else 0.0


def blockers(body):
    found = []
    for line in body.splitlines():
        if line.startswith("Blocked by:"):
            found += [int(n) for n in re.findall(r"#(\d+)", line)]
    return found


def schedule(issues, milestone, today, capacity):
    open_by_number = {i["number"]: i for i in issues if i["state"] == "OPEN"}
    parents = {i["parent"] for i in open_by_number.values() if i["parent"]}
    todo, unassigned, guessed = {}, [], []
    for n, i in open_by_number.items():
        if i["milestone"] != milestone or i["type"] == "epic" or n in parents:
            continue
        if not i["assignees"]:
            unassigned.append(n)
            continue
        estimate = i["estimate"]
        if estimate is None:
            estimate, _ = 0.5, guessed.append(n)
        todo[n] = estimate * (1 - ticked_share(i["body"]))

    children = {}
    for n, i in open_by_number.items():
        children.setdefault(i["parent"], []).append(n)

    def leaves(n):
        """A blocker that is a story stands for its open tasks."""
        if n not in children:
            return [n]
        return [leaf for child in children[n] for leaf in leaves(child)]

    deps_of = {
        n: [leaf for d in blockers(open_by_number[n]["body"]) if d in open_by_number for leaf in leaves(d)]
        for n in todo
    }
    # A task inherits the blockers of the story it belongs to.
    for n in todo:
        parent = open_by_number[n]["parent"]
        if parent in open_by_number and open_by_number[parent]["type"] == "story":
            for d in blockers(open_by_number[parent]["body"]):
                if d in open_by_number:
                    deps_of[n] += leaves(d)
    outside = sorted({d for deps in deps_of.values() for d in deps if d not in todo})

    rank = {"P0": 0, "P1": 1, "P2": 2}
    free = {}
    finish = {}
    start = {}
    while len(finish) < len(todo):
        candidates = []
        for n in todo:
            if n in finish:
                continue
            deps = [d for d in deps_of[n] if d in todo and d != n]
            if any(d not in finish for d in deps):
                continue
            i = open_by_number[n]
            begin = max([free.get(i["assignees"][0], 0.0)] + [finish[d] for d in deps])
            started = 0 if i["status"] in ("In progress", "In review") else 1
            candidates.append((begin, started, rank.get(i["prio"], 3), i["target"] or "9999", n))
        if not candidates:
            raise SystemExit("blocker cycle between: " + ", ".join("#%d" % n for n in todo if n not in finish))
        begin, *_, n = min(candidates)
        start[n] = begin
        finish[n] = begin + todo[n] / capacity
        free[open_by_number[n]["assignees"][0]] = finish[n]

    day = lambda offset: (today + dt.timedelta(days=offset)).isoformat()
    dates = {
        n: (day(int(start[n] + 1e-9)), day(max(math.ceil(finish[n] - 1e-9) - 1, 0)))
        for n in todo
    }
    return open_by_number, todo, dates, unassigned, guessed, outside


def main():
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--snapshot", default=".claude/tickets/etat.json")
    parser.add_argument("--milestone", default="MVP")
    parser.add_argument("--deadline", default="2026-12-14")
    parser.add_argument("--today", default=dt.date.today().isoformat())
    parser.add_argument("--capacity", type=float, default=1.0, help="person-days per member per day")
    parser.add_argument("--all", action="store_true", help="also list tickets whose dates do not change")
    args = parser.parse_args()

    issues = json.loads(Path(args.snapshot).read_text(encoding="utf-8"))
    by_number, todo, dates, unassigned, guessed, outside = schedule(
        issues, args.milestone, dt.date.fromisoformat(args.today), args.capacity
    )

    print("| # | Ticket | Owner | Prio | Left | Start | Target | Late |")
    print("| --- | --- | --- | --- | --- | --- | --- | --- |")
    for n in sorted(todo, key=lambda n: (dates[n], n)):
        i, (new_start, new_target) = by_number[n], dates[n]
        if not args.all and (i["start"], i["target"]) == (new_start, new_target):
            continue
        print("| #%d | %s | %s | %s | %.2f | %s -> %s | %s -> %s | %s |" % (
            n, i["title"][:60], i["assignees"][0], i["prio"] or "-", todo[n],
            i["start"] or "-", new_start, i["target"] or "-", new_target,
            "yes" if new_target > args.deadline else ""))

    print("\nLoad left in %s:" % args.milestone)
    for owner in sorted({by_number[n]["assignees"][0] for n in todo}):
        mine = [n for n in todo if by_number[n]["assignees"][0] == owner]
        late = [n for n in mine if dates[n][1] > args.deadline]
        print("- %s: %.2f j-p, ends %s, %d ticket(s) after %s" % (
            owner, sum(todo[n] for n in mine), max(dates[n][1] for n in mine), len(late), args.deadline))
    if unassigned:
        print("Unassigned, not scheduled: " + ", ".join("#%d" % n for n in sorted(unassigned)))
    if outside:
        print("Open blockers outside this schedule, ignored: " + ", ".join("#%d" % n for n in outside))
    if guessed:
        print("No estimate, counted as 0.5: " + ", ".join("#%d" % n for n in sorted(guessed)))


if __name__ == "__main__":
    main()
