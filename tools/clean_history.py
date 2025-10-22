#!/usr/bin/env python3
"""
Temporary helper script to create a mirror clone of the repository and run
`git filter-repo --replace-text` using the provided `replacements.txt`.

This script does NOT push anything to origin. It creates a cleaned mirror
at `repo-mirror.git` and a working clone `repo-cleaned` for inspection.

It will attempt to install git-filter-repo if it's missing (via pip).
After successful run it writes `history-clean-report.txt` with a brief summary
and deletes itself (per the user's request).
"""

import os
import shutil
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
TOOLS = ROOT / "tools"
REPLACEMENTS = TOOLS / "replacements.txt"
MIRROR = ROOT / "repo-mirror.git"
CLEANED = ROOT / "repo-cleaned"
REPORT = TOOLS / "history-clean-report.txt"


def run(cmd, **kw):
    print("> " + " ".join(cmd))
    subprocess.check_call(cmd, **kw)


def ensure_git_filter_repo():
    try:
        subprocess.check_call(
            ["git", "filter-repo", "--help"],
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        return
    except Exception:
        print("git-filter-repo not found, attempting to install via pip...")
        run([sys.executable, "-m", "pip", "install", "git-filter-repo"])


def main():
    if not REPLACEMENTS.exists():
        print("replacements.txt not found at", REPLACEMENTS)
        return 1

    ensure_git_filter_repo()

    # Create a bare mirror clone
    if MIRROR.exists():
        print("Removing existing mirror", MIRROR)
        shutil.rmtree(MIRROR)
    # Use --no-local to ensure a fresh copy suitable for filter-repo when cloning from a local path
    run(["git", "clone", "--mirror", "--no-local", str(ROOT), str(MIRROR)])

    # Run git filter-repo in the mirror
    cwd = str(MIRROR)
    run(["git", "filter-repo", "--replace-text", str(REPLACEMENTS)], cwd=cwd)

    # Create a normal clone to inspect
    if CLEANED.exists():
        print("Removing existing cleaned clone", CLEANED)
        shutil.rmtree(CLEANED)
    run(["git", "clone", str(MIRROR), str(CLEANED)])

    # Write a minimal report (rely on git-filter-repo output for full details)
    with open(REPORT, "w") as f:
        f.write("History cleaning performed using replacements.txt\n")
        f.write("Mirror location: {}\n".format(MIRROR))
        f.write("Cleaned working clone: {}\n".format(CLEANED))
        f.write(
            "\nPlease inspect the cleaned clone before pushing changes to origin.\n"
        )

    print("\nHistory cleaning completed. See", REPORT)

    # Delete this script as requested
    print("Deleting helper script", __file__)
    os.remove(__file__)

    return 0


if __name__ == "__main__":
    sys.exit(main())
