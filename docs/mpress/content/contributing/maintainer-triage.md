---
title: "Maintainer Triage"
description: "Triage bugs, documentation reports, and WEPs consistently"
slug: "contributing/maintainer-triage"
sourcePath: "contributing/maintainer-triage.md"
---

## Purpose

Issues record reproducible bugs and documentation problems. A WEP (Wails Enhancement Proposal) pull request records a proposed capability or change to public behaviour.

## Issue triage

- Confirm that a bug report includes a released version, platform, reproducible steps, expected behaviour, actual behaviour, and `wails3 doctor` output.
- Label confirmed reports `Bug` and apply the relevant version and platform labels. Ask for a minimal reproduction when needed.
- Keep documentation reports open when they identify a concrete documentation defect; encourage a PR when the reporter can make the change.
- Label feature requests `WEP Required`, link the WEP guide and leave them open: the issue is the parent of the WEP PR. Automation does this for issues labelled `Enhancement`.
- Move questions and support requests to GitHub Discussions or Discord.

## WEP triage

1. Check that the PR is a draft titled `[WEP] <title>` and contains only the WEP and supporting material.
2. Check that it uses the WEP template, identifies an implementor, and covers compatibility, platforms, testing, maintenance, and security/privacy.
3. Keep technical discussion on the WEP PR. Discussions are useful context but are not the decision record.
4. Record the maintainer decision in a PR comment: accepted, rejected, or withdrawn, with a short rationale.
5. For an accepted WEP, assign its number, update the WEP index, merge the WEP PR, and require implementation PRs to link back to it.

## Existing enhancement issues

Do not silently delete historical enhancement issues. Each still-relevant request stays open with the `WEP Required` label; interested contributors can open a WEP that links to it. Close duplicates with a link to the existing WEP or decision.
