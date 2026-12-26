#!/usr/bin/env bash
# Bring a published v3 release's version and changelog section back to master.
#
# master only accepts changes through the merge queue, so this opens a pull
# request and queues it. The release itself is already tagged and published:
# versions and release notes are worked out from tags, so a sync that is late or
# fails never blocks the next release.
#
# One branch is reused while its pull request is open. Releases that arrive
# before it merges are added to it, instead of opening a second pull request that
# would conflict with the first.
#
# Env: TAG                the published release tag
#      GH_TOKEN           needs Contents and Pull requests write. github.token
#                         will not do: its pull requests do not start CI.
#      GITHUB_REPOSITORY  owner/name
set -euo pipefail

BRANCH=automation/v3-release-sync
PKG=v3/internal/runtime/desktop/@wailsio/runtime

# A function, so bash has read all of it before the checkout replaces this file.
main() {
  : "${TAG:?}" "${GITHUB_REPOSITORY:?}"
  if [ -z "${GH_TOKEN:-}" ]; then
    fail "WAILS_REPO_TOKEN is not set"
  fi

  git fetch origin master
  local pr
  # A fork can have a branch of the same name; only this repository's counts.
  pr="$(gh pr list --repo "$GITHUB_REPOSITORY" --base master --head "$BRANCH" --state open \
    --json number,isCrossRepository --jq '[.[] | select(.isCrossRepository | not)][0].number // empty')" \
    || fail "could not list pull requests"

  if [ -n "$pr" ]; then
    git fetch origin "$BRANCH"
    git checkout -B "$BRANCH" FETCH_HEAD
    git merge --no-edit origin/master || fail "#$pr conflicts with master"
  else
    git checkout -B "$BRANCH" origin/master
  fi

  # Copy only the version fields: whole files from the tag would revert
  # dependency updates merged since the tested commit. A hotfix for an older
  # line must not move master's version backwards.
  local version current order
  version="$(git show "$TAG:v3/internal/version/version.txt")"
  current="$(cat v3/internal/version/version.txt)"
  order="$(cd v3/tasks/release && go run release.go --compare-versions "$version" "$current")"
  if [ "$order" = 1 ]; then
    git show "$TAG:v3/internal/version/version.txt" > v3/internal/version/version.txt
    (cd v3/tasks/release && go run release.go --sync-runtime-version "$TAG")
  else
    echo "master is already at $current; adding only the changelog section of $TAG"
  fi
  python3 v3/scripts/generate-release-changelog.py sync --tag "$TAG"

  git add v3/internal/version/version.txt "$PKG/package.json" "$PKG/package-lock.json" docs/mpress/content/changelog.md
  if ! git diff --cached --quiet; then
    git commit -m "chore(v3): sync version to $TAG"
  fi
  if git diff --quiet origin/master HEAD; then
    echo "master already has $TAG"
    return 0
  fi

  if [ -n "$pr" ]; then
    git push origin "HEAD:refs/heads/$BRANCH" || fail "could not push $BRANCH"
  else
    # No pull request uses the branch, so anything on it is left over.
    git push --force origin "HEAD:refs/heads/$BRANCH" || fail "could not push $BRANCH"
    # "chore" keeps this out of the release notes, so it cannot cause a nightly.
    pr="$(gh pr create --repo "$GITHUB_REPOSITORY" --base master --head "$BRANCH" \
      --title "chore(v3): sync release version and changelog to master" \
      --body "Opened by the v3 release workflow after publishing $TAG. It copies the version and changelog section of each published release to master. The releases are already out; merging this does not publish anything.

@coderabbitai ignore")" || fail "could not open the pull request"
  fi
  gh pr merge "$pr" --repo "$GITHUB_REPOSITORY" --auto --merge || fail "could not queue $pr"
  echo "Queued $pr to bring $TAG back to master" | tee -a "${GITHUB_STEP_SUMMARY:-/dev/null}"
}

fail() {
  echo "::error::$TAG is published, but master was not updated: $1. Check that WAILS_REPO_TOKEN has Contents and Pull requests write access, then open or merge the pull request from $BRANCH by hand."
  exit 1
}

main
exit
