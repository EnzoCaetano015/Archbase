"""Select Archbase CI jobs without skipping the workflow's merge gate."""
import json
import os
import re
import subprocess
from pathlib import Path


INSTALLERS = {
    "site/install.sh", "site/install.ps1",
    "site/public/install.sh", "site/public/install.ps1",
}
POLICY_TREES = ("docs/", ".signpath/")
ROUTING_FILES = {
    ".github/workflows/ci.yml", ".github/workflows/release.yml",
    ".github/scripts/workflow_scope.py", ".github/scripts/test_workflow_scope.py",
}
OTHER_WORKFLOWS = {
    ".github/workflows/pages.yml", ".github/workflows/portal.yml",
    ".github/workflows/planning-contracts.yml", ".github/workflows/skills.yml",
}


def classify(paths):
    scope = dict(cli=False, installer=False, policies=False)
    for path in paths:
        if path in ROUTING_FILES:
            return dict.fromkeys(scope, True)
        if path in INSTALLERS:
            scope.update(cli=True, installer=True)
        elif path in {"README.md", "LICENSE", "AGENTS.md"} or path.startswith(POLICY_TREES):
            scope["policies"] = True
        elif path == ".gitattributes":
            # Checkout conversion can affect the two published installer copies.
            return dict.fromkeys(scope, True)
        elif (path in OTHER_WORKFLOWS or path in {"scripts/verify-skills.ps1", ".gitignore", ".github/CODEOWNERS"}
              or path.startswith(("site/", "skills/", "internal/skillbundle/"))):
            continue
        else:
            # Unknown or new inputs must never silently skip the core tests.
            scope["cli"] = True
    return scope


def commit_ref(value):
    if not isinstance(value, str) or not re.fullmatch(r"[0-9a-f]{40}", value) or not int(value, 16):
        raise ValueError("event has no usable commit SHA")
    return value


def changed_paths(event_name, event):
    if event_name == "pull_request":
        pr = event["pull_request"]
        base = commit_ref(pr["base"]["sha"])
        head = commit_ref(pr["head"]["sha"])
        rev = f"{base}...{head}"
    elif event_name == "push":
        before = commit_ref(event["before"])
        after = commit_ref(event["after"])
        rev = f"{before}..{after}"
    else:
        raise ValueError("unsupported event")
    # Treat renames as a deletion and an addition so both areas get validated.
    raw = subprocess.check_output(["git", "diff", "--name-only", "--no-renames", "-z", rev, "--"])
    return [os.fsdecode(p) for p in raw.split(b"\0") if p]


def main():
    try:
        event = json.loads(Path(os.environ["GITHUB_EVENT_PATH"]).read_text(encoding="utf-8"))
        scope = classify(changed_paths(os.environ["GITHUB_EVENT_NAME"], event))
    except (OSError, KeyError, ValueError, subprocess.CalledProcessError):
        print("::warning::Could not determine the change scope; running full CI.")
        scope = dict(cli=True, installer=True, policies=True)
    with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
        for key, value in scope.items():
            print(f"{key}={str(value).lower()}", file=output)


if __name__ == "__main__":
    main()
