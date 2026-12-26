#!/usr/bin/env bash
# Bring a published v3 release's version and changelog section back to master.
#
# master only accepts changes through the merge queue, so this opens a pull
# request and queues it. The release itself is already tagged and published:
# versions and release notes are worked out from tags, so a sync that is late or
# fails never blocks the next release.
#
# The branch is rebuilt from master every time with every release that master
# lacks, so a sync that failed, conflicted or is still open is caught up by the
# next one. One branch means at most one open pull request.
#
# Env: TAG                the published release tag
#      GH_TOKEN           the release app's token or WAILS_REPO_TOKEN, with
#                         Contents and Pull requests write. github.token will
#                         not do: CI on its pull requests waits for approval.
#      GITHUB_REPOSITORY  owner/name
set -euo pipefail

BRANCH=automation/v3-release-sync
PKG=v3/internal/runtime/desktop/@wailsio/runtime

# A function, so bash has read all of it before the checkout replaces this file.
main() {
  : "${TAG:?}" "${GITHUB_REPOSITORY:?}"
  if [ -z "${GH_TOKEN:-}" ]; then
    fail "there is no release app token or WAILS_REPO_TOKEN"
  fi

  git fetch --tags origin master
  local pr
  # A fork can have a branch of the same name; only this repository's counts.
  pr="$(gh pr list --repo "$GITHUB_REPOSITORY" --base master --head "$BRANCH" --state open \
    --json number,isCrossRepository --jq '[.[] | select(.isCrossRepository | not)][0].number // empty')" \
    || fail "could not list pull requests"

  git checkout -B "$BRANCH" origin/master

  # Every release that master's changelog lacks, oldest first so the newest ends
  # on top. Other alpha, beta and rc tags are excluded: some never had a section.
  local tag current order
  for tag in $(git -c versionsort.suffix=- tag --list 'v3.*' --sort=version:refname \
    | grep -E -e '^v3\.[0-9]+\.[0-9]+(-nightly\.[0-9]{8}(\.[0-9]+)?)?$' -e "^${TAG//./\\.}\$"); do
    if [ "$tag" != "$TAG" ] && grep -q "^## ${tag//./\\.} - " docs/mpress/content/changelog.md; then
      continue
    fi
    if ! python3 v3/scripts/generate-release-changelog.py sync --tag "$tag"; then
      [ "$tag" != "$TAG" ] || fail "its changelog section could not be copied"
      echo "::warning::could not copy the changelog section of $tag to master"
      continue
    fi
    # Copy only the version fields: whole files from the tag would revert
    # dependency updates merged since the tested commit. A hotfix for an older
    # line must not move master's version backwards.
    current="$(cat v3/internal/version/version.txt)"
    order="$(cd v3/tasks/release && go run release.go --compare-versions "$tag" "$current")" \
      || fail "could not compare $tag with $current"
    if [ "$order" = 1 ]; then
      git show "$tag:v3/internal/version/version.txt" > v3/internal/version/version.txt
      (cd v3/tasks/release && go run release.go --sync-runtime-version "$tag")
    fi
  done

  git add v3/internal/version/version.txt "$PKG/package.json" "$PKG/package-lock.json" docs/mpress/content/changelog.md
  if ! git diff --cached --quiet; then
    git commit -m "chore(v3): sync version to $TAG"
  fi
  if git diff --quiet origin/master HEAD; then
    echo "master already has $TAG"
    return 0
  fi

  # The branch belongs to this script and was rebuilt above.
  git push --force origin "HEAD:refs/heads/$BRANCH" || fail "could not push $BRANCH"
  if [ -z "$pr" ]; then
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
  echo "::error::$TAG is published, but master was not updated: $1. Check that the release app or WAILS_REPO_TOKEN has Contents and Pull requests write access. The next release adds this one to its own pull request; to catch up sooner, run this script again with TAG=$TAG."
  exit 1
}

main
exit
