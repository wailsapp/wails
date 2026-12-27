#!/usr/bin/env bash
# Send the commit at HEAD to master through the merge queue.
#
# master only accepts changes through the queue, so an automated job pushes its
# own branch, opens a pull request and queues it. One branch per job means at
# most one open pull request each.
#
# Usage: queue-automation-pr.sh <branch under automation/> <title> <body>
# Env:   GH_TOKEN           a token with Contents and Pull requests write.
#                           github.token will not do: CI on its pull requests
#                           waits for approval.
#        GITHUB_REPOSITORY  owner/name
set -euo pipefail

branch=$1 title=$2 body=$3
: "${GITHUB_REPOSITORY:?}"
if [ -z "${GH_TOKEN:-}" ]; then
  echo "::error::no token to open a pull request with; set WAILS_REPO_TOKEN"
  exit 1
fi
case "$branch" in
  automation/*) ;;
  *) echo "::error::refusing to force push to $branch"; exit 1 ;;
esac

# The branch belongs to the calling job and is rebuilt on every run.
git push --force "https://x-access-token:${GH_TOKEN}@github.com/${GITHUB_REPOSITORY}.git" "HEAD:refs/heads/$branch"

# A fork can have a branch of the same name; only this repository's counts.
pr="$(gh pr list --repo "$GITHUB_REPOSITORY" --base master --head "$branch" --state open \
  --json url,isCrossRepository --jq '[.[] | select(.isCrossRepository | not)][0].url // empty')"
if [ -z "$pr" ]; then
  pr="$(gh pr create --repo "$GITHUB_REPOSITORY" --base master --head "$branch" \
    --title "$title" --body "$body

@coderabbitai ignore")"
fi
gh pr merge "$pr" --auto --merge
echo "Queued $pr" | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
