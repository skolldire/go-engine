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
        if path.suffix == ".md" and (path.name in {"README.md", "MIGRATION.md", "RELEASE_NOTES.md"} or
                                     path.parts[0] == "docs"):
            continue
        if path.name == "go.mod" and path.parent not in directories:
            raise ValueError(f"removed module: {file}")
        owner = next((parent for parent in path.parents if parent in directories), None)
        if owner is None:
            raise ValueError(f"shared or unclassified path: {file}")
        selected.add(owner)

    if not selected:
        return selected

    env = dict(os.environ, GOWORK="off", GOTOOLCHAIN="local")
    manifests = {
        directory: json.loads(command("go", "mod", "edit", "-json", str(directory / "go.mod"), env=env))
        for directory in sorted(directories)
    }
    owners = {manifest["Module"]["Path"]: directory for directory, manifest in manifests.items()}
    if len(owners) != len(manifests):
        raise ValueError("duplicate Go module paths")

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
    except (OSError, ValueError, KeyError, IndexError, subprocess.CalledProcessError) as error:
        print(f"Full validation selected: {error}", file=sys.stderr)
        print("*")
