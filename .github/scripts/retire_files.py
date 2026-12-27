#!/usr/bin/env python3
"""Take removed files back out of open PRs.

When the only thing wrong with a PR is that it still edits a file we removed,
merge the base branch, drop the file and push. Built with git plumbing: PR
content is never checked out or run. Rules: MAINTAINING.md

Dry run unless DRY_RUN=false. Pushes use PUSH_TOKEN, a short-lived GitHub App
token that the workflow gets through workload federation.
"""
import base64
import json
import os
import subprocess
import sys
import tempfile

from whose_turn import FIX_HEADLINE, fetch, gh

# Files that no longer exist and that PRs must not bring back.
RETIRED = ("v3/UNRELEASED_CHANGELOG.md",)

QUERY = """
query($owner: String!, $name: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    items: pullRequests(states: OPEN, first: 100, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes {
        number baseRefName headRefName headRefOid maintainerCanModify
        headRepository { nameWithOwner }
      }
    }
  }
}"""

COMMENT = (
    "I merged the base branch into this PR and removed {files}, which we no longer edit. "
    "Please `git pull` before pushing again. Release notes come from the PR title, or from "
    "a `## Release notes` section in the description."
)


def git(*args, env=None, ok=(0,)):
    result = subprocess.run(["git", *args], capture_output=True, text=True,
                            env={**os.environ, **(env or {})})
    if result.returncode not in ok:
        raise RuntimeError(f"git {args[0]} failed: {result.stderr.strip()}")
    return result


def plan(base, head, retired=RETIRED):
    """Return (tree, files) for a merge of `base` into `head` without the retired
    files, or None if there is nothing to do or something else conflicts."""
    merge = git("merge-tree", "--write-tree", "--name-only", "--no-messages", "-z",
                head, base, ok=(0, 1))
    tree, *conflicts = [part for part in merge.stdout.split("\0") if part]
    if set(conflicts) - set(retired):
        return None
    present = git("ls-tree", "--name-only", "-z", tree, "--", *retired).stdout
    files = [name for name in present.split("\0") if name]
    # Leave alone a file the base branch still has: it has not been removed there.
    on_base = git("ls-tree", "--name-only", "-z", base, "--", *retired).stdout.split("\0")
    files = [name for name in files if name not in on_base]
    return (tree, files) if files else None


def commit(base, head, tree, files):
    """Create the merge commit and return its id."""
    with tempfile.TemporaryDirectory() as tmp:
        env = {"GIT_INDEX_FILE": os.path.join(tmp, "index")}
        git("read-tree", tree, env=env)
        git("update-index", "--force-remove", "--", *files, env=env)
        clean = git("write-tree", env=env).stdout.strip()
    return git("commit-tree", clean, "-p", head, "-p", base, "-m",
               f"{FIX_HEADLINE}: {', '.join(files)}").stdout.strip()


def protected(repo, head_repo, branch):
    """Our own long-lived branches can be the head of a sync PR. Never push to those."""
    return head_repo == repo and (branch in ("master", "main") or branch.startswith("releases/"))


def removed_text(base, head, files):
    """The lines the PR had added to the removed files, ready to quote."""
    diff = git("diff", "--unified=0", f"{base}...{head}", "--", *files).stdout
    added = [line[1:] for line in diff.splitlines()
             if line.startswith("+") and not line.startswith("+++")]
    text = "\n".join(added).strip().replace("~~~~", "")[:3000]
    # Fenced, so that nothing in a contributor's text mentions or links anyone.
    return f"\n\nWhat you had written, in case you want it:\n\n~~~~\n{text}\n~~~~" if text else ""


def push(url, branch, oid, token):
    basic = base64.b64encode(f"x-access-token:{token}".encode()).decode()
    # Passed through the environment so the token is not in the process arguments.
    env = {"GIT_CONFIG_COUNT": "1",
           "GIT_CONFIG_KEY_0": "http.https://github.com/.extraheader",
           "GIT_CONFIG_VALUE_0": f"AUTHORIZATION: basic {basic}"}
    # Never forced: if the author pushed meanwhile, this is rejected.
    git("push", url, f"{oid}:refs/heads/{branch}", env=env)


def main():
    repo = os.environ.get("GITHUB_REPOSITORY", "wailsapp/wails")
    dry_run = os.environ.get("DRY_RUN", "true").lower() != "false"
    token = os.environ.get("PUSH_TOKEN", "")
    url = f"https://github.com/{repo}.git"
    prs = fetch(repo, QUERY)
    only = os.environ.get("ONLY_PR", "").strip()
    if only:
        prs = [pr for pr in prs if pr["number"] == int(only)]
        if not prs:
            sys.exit(f"#{only} is not an open PR")
    refs = {pr["number"]: f"refs/housekeeping/pr/{pr['number']}" for pr in prs}
    bases = {pr["baseRefName"] for pr in prs}
    git("fetch", "--quiet", "--no-tags", url,
        *[f"+refs/pull/{n}/head:{ref}" for n, ref in refs.items()],
        *[f"+refs/heads/{b}:refs/housekeeping/base/{b}" for b in bases])

    counts = {}
    for pr in prs:
        number, head = pr["number"], pr["headRefOid"]
        base = f"refs/housekeeping/base/{pr['baseRefName']}"
        try:
            found = plan(base, head)
            if not found:
                continue
            head_repo = (pr["headRepository"] or {}).get("nameWithOwner")
            if (not head_repo or protected(repo, head_repo, pr["headRefName"])
                    or (head_repo != repo and not pr["maintainerCanModify"])):
                outcome = "cannot push"
            elif dry_run:
                outcome = "would fix"
            elif not token:
                outcome = "no PUSH_TOKEN"
            else:
                push(f"https://github.com/{head_repo}.git", pr["headRefName"],
                     commit(base, head, *found), token)
                gh("api", f"repos/{repo}/issues/{number}/comments", "-f",
                   "body=" + COMMENT.format(files=", ".join(f"`{f}`" for f in found[1]))
                   + removed_text(base, head, found[1]))
                outcome = "fixed"
        except (RuntimeError, subprocess.CalledProcessError) as error:
            # One awkward PR must not stop the rest.
            print(f"#{number}: {error}", file=sys.stderr)
            outcome = "failed"
        print(f"{outcome} pr #{number}")
        counts[outcome] = counts.get(outcome, 0) + 1
    print(json.dumps({"dry_run": dry_run, "retired_files": counts}))


if __name__ == "__main__":
    sys.exit(main())
