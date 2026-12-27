#!/usr/bin/env python3
"""Label open issues and PRs that are waiting on their author.

Rules: MAINTAINING.md

Dry run unless DRY_RUN=false. All state lives in GitHub. Closing is done by
actions/stale in .github/workflows/housekeeping.yml, never by this script.
"""
import functools
import json
import os
import subprocess
import sys
import urllib.parse

WAITING = "awaiting feedback"
CONFLICT = "merge conflict"
CLOSING = "closing soon"
EXEMPT = {"security", "on hold", "p0", "release-blocker", "regression"}
# First words of the commits retire_files.py pushes; they are not the author's.
FIX_HEADLINE = "chore: merge base and drop removed files"
# Accounts whose "request changes" must not start a closing clock.
AGENT_REVIEWERS = {"taliesin-ai"}

CONFLICT_COMMENT = (
    "This PR has merge conflicts with its base branch. Please rebase or merge the base "
    "branch when you can.\n\n"
    "If `v3/UNRELEASED_CHANGELOG.md` is one of the conflicts: that file has been removed "
    "and should no longer be edited. After merging the base branch, run "
    "`git rm v3/UNRELEASED_CHANGELOG.md` and commit. If you want to word the release note "
    "yourself, add a `## Release notes` section to the PR description.\n\n"
    "PRs that stay conflicting and quiet are closed; see "
    "[how Wails is maintained](https://github.com/{repo}/blob/master/"
    "MAINTAINING.md). You are welcome to reopen it."
)

FIELDS = """
  number isDraft mergeable
  author { login __typename }
  labels(first: 30) { nodes { name } }
  comments(last: 50) { nodes { createdAt author { login } } }
  reviews(last: 50) { nodes { state submittedAt author { login __typename } } }
  commits(last: 5) { nodes { commit { committedDate messageHeadline } } }
  timelineItems(last: 50, itemTypes: [LABELED_EVENT, UNLABELED_EVENT, HEAD_REF_FORCE_PUSHED_EVENT]) {
    nodes {
      __typename
      ... on LabeledEvent { createdAt label { name } }
      ... on UnlabeledEvent { createdAt label { name } }
      ... on HeadRefForcePushedEvent { createdAt }
    }
  }
"""

PR_QUERY = """
query($owner: String!, $name: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    items: pullRequests(states: OPEN, first: 25, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes { %s }
    }
  }
}""" % FIELDS

ISSUE_QUERY = """
query($owner: String!, $name: String!, $endCursor: String) {
  repository(owner: $owner, name: $name) {
    items: issues(states: OPEN, labels: ["%s"], first: 50, after: $endCursor) {
      pageInfo { hasNextPage endCursor }
      nodes {
        number
        author { login __typename }
        labels(first: 30) { nodes { name } }
        comments(last: 50) { nodes { createdAt author { login } } }
        timelineItems(last: 50, itemTypes: [LABELED_EVENT]) {
          nodes { __typename ... on LabeledEvent { createdAt label { name } } }
        }
      }
    }
  }
}""" % WAITING


def login(node):
    return ((node or {}).get("author") or {}).get("login", "")


def nodes(item, key):
    return (item.get(key) or {}).get("nodes", [])


def labels(item):
    return {label["name"].lower() for label in nodes(item, "labels")}


def latest_event(item, kind, label):
    """Time of the newest (un)labelling of `label`, or "" if none."""
    return max((e["createdAt"] for e in nodes(item, "timelineItems")
                if e["__typename"] == kind and e["label"]["name"].lower() == label), default="")


def author_activity(item):
    """Time of the author's newest comment, review reply or push, or ""."""
    author = login(item)
    times = [c["createdAt"] for c in nodes(item, "comments") if login(c) == author]
    times += [r["submittedAt"] for r in nodes(item, "reviews")
              if login(r) == author and r["submittedAt"]]
    times += [c["commit"]["committedDate"] for c in nodes(item, "commits")
              if not c["commit"].get("messageHeadline", "").startswith(FIX_HEADLINE)]
    times += [e["createdAt"] for e in nodes(item, "timelineItems")
              if e["__typename"] == "HeadRefForcePushedEvent"]
    return max(times, default="")


def changes_requested_at(item, is_maintainer):
    """Time of the newest standing request for changes by a maintainer, or ""."""
    verdicts = {}
    for review in sorted(nodes(item, "reviews"), key=lambda r: r["submittedAt"] or ""):
        who = login(review)
        if (review["state"] in ("APPROVED", "CHANGES_REQUESTED", "DISMISSED")
                and review["author"] and review["author"]["__typename"] != "Bot"
                and who not in AGENT_REVIEWERS and who != login(item)):
            verdicts[who] = review
    return max((r["submittedAt"] for who, r in verdicts.items()
                if r["state"] == "CHANGES_REQUESTED" and is_maintainer(who)), default="")


def decide(item, is_pr, is_maintainer):
    """Return the label changes for one item as a list of (verb, label)."""
    have = labels(item)
    if have & EXEMPT:
        return []
    actions = []
    waiting = WAITING in have

    if waiting and author_activity(item) > latest_event(item, "LabeledEvent", WAITING):
        actions.append(("remove", WAITING))
        waiting = False

    # Never start a clock on a draft (WEPs wait on us) or on a maintainer's PR.
    author = item.get("author")
    external = (is_pr and author and author["__typename"] != "Bot"
                and not item["isDraft"] and not is_maintainer(author["login"]))

    if external and WAITING not in have:
        asked = changes_requested_at(item, is_maintainer)
        if (asked and asked > author_activity(item)
                and asked > latest_event(item, "UnlabeledEvent", WAITING)):
            actions.append(("add", WAITING))
            waiting = True

    conflicting = CONFLICT in have
    if is_pr and item["mergeable"] == "CONFLICTING" and external and not conflicting:
        actions.append(("add", CONFLICT))
        conflicting = True
    elif is_pr and item["mergeable"] == "MERGEABLE" and conflicting:
        actions.append(("remove", CONFLICT))
        conflicting = False
    # mergeable == UNKNOWN: GitHub is still computing it, so leave it alone.

    if CLOSING in have and not waiting and not conflicting:
        actions.append(("remove", CLOSING))
    return actions


def gh(*args):
    return subprocess.run(["gh", *args], check=True, capture_output=True, text=True).stdout


def fetch(repo, query):
    owner, name = repo.split("/")
    pages = json.loads(gh("api", "graphql", "--paginate", "--slurp", "-f", f"query={query}",
                          "-f", f"owner={owner}", "-f", f"name={name}"))
    return [node for page in pages for node in page["data"]["repository"]["items"]["nodes"]]


def apply(repo, number, verb, label):
    # REST rather than `gh pr edit`: it creates a missing label instead of failing.
    path = f"repos/{repo}/issues/{number}"
    if verb == "remove":
        gh("api", "-X", "DELETE", f"{path}/labels/{urllib.parse.quote(label)}")
        return
    gh("api", f"{path}/labels", "-f", f"labels[]={label}")
    if label == CONFLICT:
        gh("api", f"{path}/comments", "-f", f"body={CONFLICT_COMMENT.format(repo=repo)}")


def main():
    repo = os.environ.get("GITHUB_REPOSITORY", "wailsapp/wails")
    dry_run = os.environ.get("DRY_RUN", "true").lower() != "false"

    @functools.lru_cache(maxsize=None)
    def is_maintainer(user):
        level = gh("api", f"repos/{repo}/collaborators/{user}/permission", "--jq", ".permission")
        return level.strip() in ("admin", "write")

    counts, unknown = {}, 0
    for is_pr, query in ((True, PR_QUERY), (False, ISSUE_QUERY)):
        for item in fetch(repo, query):
            unknown += is_pr and item["mergeable"] == "UNKNOWN"
            for verb, label in decide(item, is_pr, is_maintainer):
                kind = "pr" if is_pr else "issue"
                number = str(item["number"])
                print(f"{'DRY ' if dry_run else ''}{verb} '{label}' {kind} #{number}")
                counts[f"{verb} '{label}'"] = counts.get(f"{verb} '{label}'", 0) + 1
                if dry_run:
                    continue
                apply(repo, number, verb, label)
    print(json.dumps({"dry_run": dry_run, "changes": counts, "mergeable_unknown": unknown}))


if __name__ == "__main__":
    sys.exit(main())
