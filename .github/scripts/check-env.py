#!/usr/bin/env python3
"""Checks that the .env.example files document every environment variable (code contract, section 15).

It fails when the code or a Compose file reads a variable that the matching .env.example does not
list, when a variable has no description, and when a secret has a value that is not marked as
development only. Run it from the repository root; it needs nothing but Python.

    python3 .github/scripts/check-env.py [repository root]
"""

import re
import sys
from pathlib import Path

ASSIGNMENT = re.compile(r"^(?:# ?)?([A-Z][A-Z0-9_]*)=(.*)$")
SECRET = re.compile(r"(PASSWORD|SECRET|_KEY|_DSN)$")
DEVELOPMENT = re.compile(r"development|développement", re.IGNORECASE)

GO_TAG = re.compile(r'\benv:"([A-Z][A-Z0-9_]*)[",]')
GO_GETENV = re.compile(r'\b(?:Getenv|LookupEnv)\("([A-Z][A-Z0-9_]*)"\)')
GO_PREFIX = re.compile(r'\bEnvPrefix:\s*"([A-Z]+)_"')
MANIFEST = re.compile(r"^\s*client_(?:id|secret)_env:\s*([A-Z][A-Z0-9_]*)", re.MULTILINE)
# "$$" is an escaped dollar: the variable belongs to the container.
COMPOSE = re.compile(r"(?<!\$)\$\{([A-Z][A-Z0-9_]*)")
SCRIPT = re.compile(r"\b(?:process\.env|import\.meta\.env|env)\.([A-Z][A-Z0-9_]*)")

# Set by Compose, by Vite and by the tools, not by a person.
PROVIDED = {"COMPOSE_PROJECT_NAME", "DEV", "PROD", "MODE", "SSR", "BASE_URL", "NODE_ENV", "CI"}
SKIPPED = {"node_modules", "dist", "gen", ".storybook", "spikes"}


def sources(directory, *suffixes):
    """Yields the source files below a directory, without tests, tools and generated code."""
    for path in sorted(directory.rglob("*")):
        if path.suffix in suffixes and path.is_file() and not SKIPPED & set(path.parts):
            if not re.search(r"_test\.go$|\.test\.tsx?$|\.gen\.", path.name):
                yield path


def read_example(path):
    """Returns the variables of an example file and its problems.

    A block is a run of lines without an empty one: its comments describe all its variables. A
    commented assignment documents an optional variable.
    """
    names, problems = set(), []
    if not path.is_file():
        return names, problems
    for block in re.split(r"\n\s*\n", path.read_text(encoding="utf-8")):
        # The value of a commented assignment may be prose ("# A=1 enables it"): only a comment
        # that is no assignment describes.
        comment = ""
        for line in block.splitlines():
            found = ASSIGNMENT.match(line)
            if not found:
                comment += line if line.startswith("#") else ""
                continue
            name, value = found.groups()
            names.add(name)
            if not comment.strip("# -"):
                problems.append(f"{path}: {name} has no description")
            elif SECRET.search(name) and value and not DEVELOPMENT.search(comment):
                problems.append(f"{path}: {name} is a secret with a value that is not marked as development only")
    return names, problems


def read_variables(root):
    """Yields (variable, file that reads it, example file that must document it)."""
    commands = root / "server" / "cmd"
    services = sorted(d.name for d in commands.iterdir() if d.is_dir()) if commands.is_dir() else []
    common = root / ".env.example"

    def example(service):
        return commands / service / ".env.example"

    # Services built on the shared runtime of internal/platform, which adds its own variables.
    on_platform = [
        service
        for service in services
        if any(GO_PREFIX.search(f.read_text(encoding="utf-8")) for f in sources(commands / service, ".go"))
    ]
    for path in sources(root / "server", ".go"):
        text = path.read_text(encoding="utf-8")
        area = path.relative_to(root / "server").parts[1:2]
        service_code = bool(area) and area[0] in services
        owners = [area[0]] if service_code else on_platform
        for name in GO_TAG.findall(text):
            for service in owners:
                yield f"{service.upper()}_{name}", path, example(service)
        for name in GO_GETENV.findall(text):
            yield name, path, example(area[0]) if service_code else common
    for path in sources(root / "server" / "internal" / "connector", ".yaml"):
        for name in MANIFEST.findall(path.read_text(encoding="utf-8")):
            yield name, path, example("connector")
    for path in sorted(root.glob("compose*.yaml")):
        lines = path.read_text(encoding="utf-8").splitlines()
        for line in lines:
            if not line.lstrip().startswith("#"):
                for name in COMPOSE.findall(line):
                    yield name, path, common
    for client in ("web", "mobile"):
        for path in sources(root / client, ".ts", ".tsx", ".js", ".mjs"):
            for name in SCRIPT.findall(path.read_text(encoding="utf-8")):
                yield name, path, root / client / ".env.example"


def check(root):
    """Returns the problems of a repository, one sentence each."""
    examples, problems, missing = {}, [], {}
    for path in [root / ".env.example", *sorted(root.glob("server/cmd/*/.env.example")), root / "web/.env.example"]:
        examples[path], found = read_example(path)
        problems += found
    for name, source, path in read_variables(root):
        if path not in examples:
            examples[path], found = read_example(path)
            problems += found
        if name not in PROVIDED and name not in examples[path]:
            missing.setdefault((name, path), source)
    problems += [
        f"{source.relative_to(root)} reads {name}, which {path.relative_to(root)} does not document"
        for (name, path), source in missing.items()
    ]
    return [problem.replace(f"{root}/", "") for problem in problems]


def main():
    root = Path(sys.argv[1] if len(sys.argv) > 1 else ".").resolve()
    problems = check(root)
    for problem in problems:
        print(f"::error::{problem}")
    if not problems:
        print("Every environment variable is documented.")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
