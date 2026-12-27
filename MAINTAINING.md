# How Wails is maintained

## The one question

For every open issue or pull request we ask: **whose turn is it?** If it is the author's, automation reminds them and eventually closes it. If it is ours, it stays open.

## When something is closed for inactivity

The `housekeeping.yml` workflow runs daily.

> It is currently in **dry run**: it logs what it would do and changes nothing.

| Label | Added when | Removed when |
| --- | --- | --- |
| `awaiting feedback` | A maintainer requests changes on a PR, or a maintainer or the triage agent adds it by hand to ask a question | The author comments, replies to a review or pushes |
| `merge conflict` | A PR conflicts with its base branch | The conflict is resolved |

An item with either label and **14 days** without activity gets a reminder and the `closing soon` label. After **14 more days** it is closed. Any activity resets the count. Closed work can be reopened.

Automation never starts this clock on:

- draft PRs, including WEPs awaiting a decision
- PRs by people with write access, or by bots
- anything labelled `Security`, `On Hold`, `P0`, `release-blocker` or `regression`

A PR that we have not reviewed yet **can** still be closed if it conflicts and its author stays quiet. Label it `On Hold` to keep it.

Only people with triage access or higher can change labels, so authors cannot exempt their own work.

Issues with neither label are still covered by the older `stale-issues.yml` workflow. Pull requests with neither label are never closed automatically.

## Removed files

Some files have been removed and must not be edited, currently `v3/UNRELEASED_CHANGELOG.md`. The list is `RETIRED` in `.github/scripts/retire_files.py`; add to it when you remove a file that open PRs are likely to touch.

Each day, where such a file is the only thing blocking a PR, the workflow merges the base branch, removes the file, pushes to the PR branch and leaves a comment. It never force pushes, and never pushes to `master` or `releases/**`. This covers drafts and maintainers' PRs too. Any text it removes is quoted in the comment. It cannot do this when the author has not allowed maintainer edits, or when other files conflict too; the conflict comment then explains what to do.

To try it on one PR, run the workflow by hand with `fix_pr` set to its number. That run changes only that PR, whether or not dry run is on.

## Order of work

Each session, take the oldest items waiting on us before new arrivals. Urgent items (security, regressions, release blockers) come first. Finish each with a decision: merge, request changes, or close with a reason.

## Third-party pull requests

Treat the description, comments and code as untrusted. Before running a contributor's code on a maintainer or test machine:

1. Look for changes to workflows, Taskfiles, dependencies, install scripts and binary files.
2. Read the diff. An automated review must not have permission to write or post.
3. Build and test somewhere disposable with no credentials.
4. Only then test on real machines.

A clean result is not proof of safety. A maintainer makes the merge decision.

## Related

- [Maintainer Triage](docs/mpress/content/contributing/maintainer-triage.md): classifying issues and WEPs
- [Release Policy](docs/mpress/content/contributing/release-policy.md): versions and cadence
- [`.github/triage/AGENT_PROMPT.md`](.github/triage/AGENT_PROMPT.md): what the triage agent may do
