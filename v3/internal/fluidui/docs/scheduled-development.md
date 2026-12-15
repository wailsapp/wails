# Scheduled development and publishing

The owner authorizes the FluidUI improvement schedule to commit validated changes
and push each commit to `origin/main`. The schedule still checks the chat's active
goal and overlapping work before touching the repository.

After tests and review, commit the coherent increment, then run:

```sh
python3 scripts/push-main.py
```

The script requires a clean `main` checkout, checks both fetch and push URLs,
fetches remote main, refuses divergence, pushes without force, and verifies that
the remote commit matches local HEAD. It uses the existing `gh` authentication
for `leaanthony` without storing credentials in files or remote URLs. It does not
commit files, perform merges, replace validation, grant permissions, or bypass
host approval rules. Releases and deployments remain separately authorized.

If validation or push fails, keep the work, record the blocker in the relevant
GitHub issue, and report the failure. Do not describe a local commit as shipped.
Successful schedule updates should link the pushed commit and issue.
