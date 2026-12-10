#!/usr/bin/env python3
"""Print affected module directories, one per line, or '*' for full validation."""

import json
import os
from pathlib import Path
import subprocess
import sys


def command(*args, **kwargs):
    return subprocess.check_output(args, **kwargs)


def paths(*args):
    return [os.fsdecode(path) for path in command("git", *args).split(b"\0") if path]


def catalog_rows(content):
    rows = {}
    for line in content.splitlines():
        if not line or line.startswith("#"):
            continue
        fields = line.split("\t")
        if len(fields) != 8 or fields[0] in rows:
            raise ValueError("invalid module catalog")
        rows[fields[0]] = fields
    return rows


def catalog_bumps(base):
    previous = catalog_rows(command("git", "show", f"{base}:modules.tsv", text=True))
    current = catalog_rows(Path("modules.tsv").read_text())
    if previous.keys() != current.keys():
        raise ValueError("catalog membership changed")
    bumped = set()
    for directory, row in current.items():
        old = previous[directory]
        if old[:4] != row[:4] or old[5:] != row[5:]:
            raise ValueError(f"catalog structure changed for {directory}")
        if old[4] != row[4]:
            bumped.add(Path(directory))
    return bumped


def checksum_entries(content):
    entries = {}
    for line in content.splitlines():
        module, version, checksum = line.split()
        key = (module, version)
        if key in entries or not checksum.startswith("h1:"):
            raise ValueError("invalid workspace checksum file")
        entries[key] = checksum
    return entries


def checksum_consumers(base, owners):
    previous = checksum_entries(command("git", "show", f"{base}:go.work.sum", text=True))
    current = checksum_entries(Path("go.work.sum").read_text())
    if previous.items() - current.items():
        raise ValueError("workspace checksums were removed or replaced")
    pending = {module for module, _ in current.keys() - previous.keys()}
    if not pending:
        return set()

    # Only workspace builds read go.work.sum. Walk the workspace graph backwards
    # by module path, including indirect dependencies at any selected version.
    env = dict(os.environ, GOWORK=str(Path("go.work").resolve()), GOTOOLCHAIN="local")
    graph = command("go", "mod", "graph", text=True, env=env, timeout=120)
    consumers = {}
    for line in graph.splitlines():
        consumer, dependency = (node.split("@", 1)[0] for node in line.split())
        consumers.setdefault(dependency, set()).add(consumer)

    selected = set()
    seen = set()
    while pending:
        module = pending.pop()
        if module not in consumers:
            raise ValueError(f"unattributed workspace checksum or dependency: {module}")
        seen.add(module)
        for consumer in consumers[module]:
            if consumer in owners:
                selected.add(owners[consumer])
            elif consumer not in seen:
                pending.add(consumer)
    if not selected:
        raise ValueError("workspace checksums have no tracked consumers")
    return selected


def affected(base):
    # Checkout on pull_request tests a merge commit. Require the exact event base
    # to be available and included in the checkout before comparing trees.
    command("git", "merge-base", "--is-ancestor", base, "HEAD")
    changed = paths("diff", "--name-only", "-z", "--no-renames", base, "HEAD", "--")
    directories = {
        Path(file).parent for file in paths("ls-files", "-z", "--", "go.mod", "*/go.mod")
        if "testdata" not in Path(file).parts
    }
    selected = set()
    for file in changed:
        path = Path(file)
        if file == "modules.tsv":
            selected.update(catalog_bumps(base))
            continue
        if file == "go.work.sum":
            continue
        if path.suffix == ".md" and (path.name in {"README.md", "MIGRATION.md", "RELEASE_NOTES.md"} or
                                     path.parts[0] == "docs"):
            continue
        if path.name == "go.mod" and path.parent not in directories:
            raise ValueError(f"removed module: {file}")
        owner = next((parent for parent in path.parents if parent in directories), None)
        if owner is None:
            raise ValueError(f"shared or unclassified path: {file}")
        selected.add(owner)

    if not selected <= directories:
        raise ValueError("catalog bump references an untracked module")
    if not selected and "go.work.sum" not in changed:
        return selected

    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local")
    manifests = {
        directory: json.loads(command("go", "mod", "edit", "-json", str(directory / "go.mod"), env=env))
        for directory in sorted(directories)
    }
    owners = {manifest["Module"]["Path"]: directory for directory, manifest in manifests.items()}
    if len(owners) != len(manifests):
        raise ValueError("duplicate Go module paths")

    if "go.work.sum" in changed:
        selected.update(checksum_consumers(base, owners))

    consumers = {directory: set() for directory in directories}
    root = Path.cwd()
    for directory, manifest in manifests.items():
        for requirement in manifest.get("Require") or []:
            dependency = owners.get(requirement["Path"])
            if dependency is not None:
                consumers[dependency].add(directory)
        for replacement in manifest.get("Replace") or []:
            target = replacement["New"]
            if not target.get("Version"):
                dependency = (root / directory / target["Path"]).resolve().relative_to(root)
                if dependency not in directories:
                    raise ValueError(f"untracked replacement target: {dependency}")
                consumers[dependency].add(directory)

    pending = list(selected)
    while pending:
        for dependent in consumers[pending.pop()] - selected:
            selected.add(dependent)
            pending.append(dependent)
    return selected


if __name__ == "__main__":
    try:
        for module in sorted(affected(sys.argv[1])):
            print(module)
    except (OSError, ValueError, KeyError, IndexError, subprocess.SubprocessError) as error:
        print(f"Full validation selected: {error}", file=sys.stderr)
        print("*")
