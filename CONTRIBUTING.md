# Contributing to Wails

Thanks for your interest in contributing! Wails has two active tracks. Pick the one that matches the change you want to make.

## v2 (stable)

- Source: the `v2/` directory on the `master` branch.
- Docs: [v2.wails.io](https://v2.wails.io/).
- Detailed contributor guide: [v2.wails.io/community-guide](https://v2.wails.io/community-guide).
- Changelog: none to edit. Release notes are published on [GitHub Releases](https://github.com/wailsapp/wails/releases) from the titles of commits that change `v2/`.

## v3

- Source: the `v3/` directory on `master`. Target ordinary contributions at `master`; release branches are maintainer-managed.
- Release scope: fixes and new features ship in the fortnightly release, which bumps the minor version (`vX.Y.0`); dated nightly pre-releases preview it. Urgent fixes ship as hotfixes, which bump the patch version. See the [release policy](docs/mpress/content/contributing/release-policy.md).
- Docs: [wails.io](https://wails.io/).
- Detailed contributor guide: [wails.io/contributing](https://wails.io/contributing/).
- **Documentation contributions:** [download M-Press and follow the contributor walkthrough](docs/mpress/content/contributing/documentation.md). You can preview and edit the docs without building Wails.
- Changelog: v3 release notes are generated at release time from merged PRs. Describe the user-visible impact in the PR title or an optional `## Release notes` section in the description. **DO NOT EDIT or recreate `v3/UNRELEASED_CHANGELOG.md`**; it has been removed. Do not edit the published `docs/mpress/content/changelog.md` in ordinary contributions. Changelog automation maintenance and requested release-note corrections are separate maintainer work.
- **New functionality and changes to public behaviour require a [Wails Enhancement Proposal (WEP)](v3/wep/README.md)** before implementation. Open the WEP as a draft PR and link the feature-request issue if there is one. The issue stays open as the parent. [Ideas](https://github.com/wailsapp/wails/discussions/categories/ideas) is available for optional early discussion.

## Pull request checklist

- One feature or fix per PR.
- For v2, write commit titles that explain the change to users. For v3, describe the change in the PR and leave the generated changelog files to automation.
- Follow the existing coding style in the area you're touching.
- Add tests where it makes sense.

## Inactive issues and pull requests

If we're waiting on you, or your PR has merge conflicts, we'll remind you after 14 quiet days and close it 14 days later. A comment or a push keeps it open, and you're welcome to reopen anything we close.

`v3/UNRELEASED_CHANGELOG.md` has been removed. If it conflicts, merge `master`, then run `git rm v3/UNRELEASED_CHANGELOG.md` and commit.

## Licence and provenance

Wails is released under the [MIT Licence](LICENSE), and contributions come in
under the same terms. By opening a pull request you confirm that:

- You wrote the contribution yourself, or you have the right to submit it.
- You are licensing it to the project under the MIT Licence.
- Any third-party code included in it is compatibly licensed, and its origin
  and licence are stated in the pull request.

There is no CLA to sign and no sign-off trailer to add. If you are unsure
whether something you want to include is safe to contribute, ask in the pull
request before merging rather than after: sorting out the provenance of code
that has already shipped is considerably harder than sorting it out up front.
