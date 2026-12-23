# Physical macOS CJK control (#113)

This is the maintained replacement for the unlaunched cache prototype for
[issue #113](https://github.com/wailsapp/wails/issues/113). Physical user
readiness is still pending. The work here prepares the tooling; it does not
establish that Pinyin composition or candidate placement works.

`run.py` defaults to a plan-only message and makes no platform calls. Do not pass
`--user-ready` until the coordinator has relayed actual availability and reviewed
the fresh run. No synthetic input is generated. No Safari restart, input-service
restart, language change or personal-window capture is part of this control.

## Compile-only preflight

On macOS, from this directory:

```sh
python3 -m unittest discover -p 'test_*.py' -v
python3 build.py --output "$HOME/Library/Caches/fluidui-physical113-preflight-new"
python3 run.py
```

The output must be a new exclusive directory outside the repository. Building
does not launch any generated executable. The recipe typechecks and compiles
the controller, maintained Cocoa reference and maintained capture helper with
`-target arm64-apple-macos14.0`. It compiles the maintained source-inventory
helper with the same target, writes bundle `LSMinimumSystemVersion=14.0`, and
checks every binary with `vtool -show-build`. Build commands, hashes and metadata
are retained in the private cache receipt.

The controller pumps the main RunLoop during waiting and restoration. This
avoids the stale long-lived NSWorkspace observation demonstrated by the earlier
issue #97 challenge. The old prototype's default compiler target was macOS 28,
which the macOS 27.2 host could not launch; explicit deployment metadata removes
that packaging prerequisite. Neither compile-only check is a GUI restoration
test.

## Future physical control

The runner uses a new foreground/source/private baseline for each invocation.
It launches the verified owned Cocoa fixture and waits for matching PID,
foreground, key window, field editor and input-context/client identities.
Only then does the existing `../with_source.py` perform its journaled temporary
Pinyin selection. The observer writes `ready-for-physical-input.json` when the
owned client is ready for the user to type `nihao`, without Space or Enter.

The maintained reference at `../../../artifacts/macos-ime-context/reference.swift`
already emits `firstRect` caret geometry in screen points and primary-screen
height. The existing capture helper observes only owned/SCIM windows. A first
physical preedit observation is a discriminator for the earlier literal-text
failure; it does not complete cancel/commit/undo, candidate geometry or FluidUI
native/browser acceptance.

## Cleanup and limits

Every action exception uses the same cleanup boundary, including failures before
the source transaction starts. Cleanup first asks the source runner to finish
its own rollback, then checks the original full source/private baseline. The
owned fixture stays alive while the controller restores the original opaque
window or explicit nil-window identity. Only afterwards is the verified owned
fixture terminated. Five fresh reads check foreground/source/private restoration.

Observed external foreground changes stop activation, even if focus later
returns to the fixture. Changed original window identity also refuses activation.
Unknown source/private changes, changed process identity, rollback timeout or
failed restoration preserve the owned fixture/controller and private journal for
bounded recovery; they are failures, not successful cleanup. The controller has
a 180-second lifetime. No historical foreground PID or owned-window fallback is
assumed. Physical typing is expected, so unchanged key-event counters are not a
restoration requirement.

The mocked tests cover outer failures before/after launch, qualification,
transaction and reporting; interrupts; external focus; source/identity drift;
rollback timeout; and failed restoration. They prove the runner's decisions,
not real GUI behaviour. Until explicit readiness and a separately reviewed run,
the fixture remains unlaunched and issue #113 remains open.
