#!/usr/bin/env python3
"""Require complete translations and audit their protected structure.

Missing, empty or orphaned translation files always fail. Audit findings mean a
translation is stale or damaged relative to its English source; they are
reported as warnings so an English-only edit does not block a pull request
while the translation sync workflow catches up. Pass --strict to fail on them.

M-Press does the checking; this script holds the Wails policy.
"""

import argparse
from pathlib import Path
import subprocess
import sys


def command(mpress, strict):
    result = [mpress, "translate", "check",
              "--exceptions", "docs/mpress/translation/audit-exceptions.json",
              # The translated changelogs were imported before M-Press segment
              # tracking and have a known audit baseline mismatch. Coverage is
              # still checked for them.
              "--exclude-audit", "changelog.md"]
    if not strict:
        result.append("--warn")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--mpress", default="mpress", help="path to the M-Press CLI")
    parser.add_argument("--strict", action="store_true",
                        help="fail on translation audit findings instead of warning")
    args = parser.parse_args()
    repository = Path(__file__).resolve().parents[3]
    return subprocess.run(command(args.mpress, args.strict), cwd=repository).returncode


if __name__ == "__main__":
    sys.exit(main())
