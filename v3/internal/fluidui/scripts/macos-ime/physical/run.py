#!/usr/bin/env python3
"""Issue #113 physical control. Default is plan-only; readiness must be relayed first."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import plistlib
import signal
import subprocess
import sys
import time
import uuid

from session import Session, guarded, same_source
from build import MINIMUM_OS, TARGET


def wait_for(predicate, timeout, message):
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if predicate():
            return
        time.sleep(.05)
    raise TimeoutError(message)


def wait_transaction(session):
    deadline = time.monotonic() + 120
    while session.transaction.poll() is None:
        if session.holder.poll() is not None or (session.run / "guard-failure.json").exists():
            raise RuntimeError("Foreground controller observed a change; stop physical control")
        if time.monotonic() >= deadline:
            raise TimeoutError("Physical/source control exceeded its bounded lifetime")
        time.sleep(.1)
    if session.transaction.returncode:
        raise RuntimeError("Physical/source control failed; no retry")


def execute(prepared):
    os.umask(0o077)
    tools = Path(__file__).resolve().parent
    helper = prepared / "input-sources"
    binary = prepared / "Cocoa Physical IME113.app/Contents/MacOS/cocoa-context"
    build = json.loads((prepared / "build-receipt.json").read_text())
    expected = {"foreground", "capture", "input-sources",
                "Cocoa Physical IME113.app/Contents/MacOS/cocoa-context"}
    if (build.get("passed") is not True or build.get("target") != TARGET or
            build.get("bundleMinimumOS") != MINIMUM_OS or set(build["binariesSHA256"]) != expected):
        raise RuntimeError("Complete compatible compile-only build receipt required; no launch")
    for name, digest in build["binariesSHA256"].items():
        if hashlib.sha256((prepared / name).read_bytes()).hexdigest() != digest:
            raise RuntimeError("Prepared binary identity differs from its build receipt")
    run = prepared / "runs" / uuid.uuid4().hex
    run.mkdir(parents=True, mode=0o700)
    read = lambda: plistlib.loads(subprocess.check_output([str(helper), "--private-state"]))
    initial = read()
    subprocess.run([str(helper), "--snapshot", str(run / "pre-launch-private.plist")],
                   check=True, stdout=subprocess.DEVNULL)
    if not same_source(initial, read()):
        raise RuntimeError("Source baseline changed before launch")
    receipt = {"issue": 113, "syntheticTextEventsSent": 0, "physicalReadinessRelayed": True}
    print(json.dumps({"ownedRunDirectory": str(run), "phase": "preparing"}), flush=True)

    def owns(pid):
        result = subprocess.run(["/bin/ps", "-p", str(pid), "-o", "comm="],
                                stdout=subprocess.PIPE, text=True)
        return result.returncode == 0 and result.stdout.strip() == str(binary)

    session = Session(run, initial, read, owns)

    def action():
        with (run / "foreground.log").open("w") as log:
            session.holder = subprocess.Popen([str(prepared / "foreground"), "--hold", str(run),
                                               str(binary)], stdout=log, stderr=subprocess.STDOUT)
        wait_for(lambda: (run / "foreground-ready.json").exists(), 5,
                 "Opaque foreground guard unavailable; no fixture launch")
        ready = json.loads((run / "foreground-ready.json").read_text())
        current = read()
        if (session.holder.poll() is not None or ready["foregroundPID"] != initial["foregroundPID"] or
                current["foregroundPID"] != initial["foregroundPID"] or not same_source(initial, current)):
            raise RuntimeError("Fresh foreground/source baseline changed; no launch")
        with (run / "fixture.log").open("w") as log:
            session.app = subprocess.Popen([str(binary), str(run / "state.json")],
                                           stdout=log, stderr=subprocess.STDOUT)
        (run / "owned-pid.json").write_text(json.dumps({"pid": session.app.pid}))

        def qualified():
            if session.holder.poll() is not None or session.app.poll() is not None or (run / "guard-failure.json").exists():
                raise RuntimeError("Owned fixture/controller or foreground guard failed")
            current = read()
            if not same_source(initial, current) or current["foregroundPID"] not in (
                initial["foregroundPID"], session.app.pid
            ):
                raise RuntimeError("External foreground/source change during qualification")
            try:
                state = json.loads((run / "state.json").read_text())
            except (FileNotFoundError, json.JSONDecodeError):
                return False
            flags = ("appActive", "keyWindow", "firstResponderIsEditor", "currentContextIsEditorContext",
                     "contextClientIsEditor", "currentClientIsEditor")
            return (state["PID"] == session.app.pid and owns(session.app.pid) and
                    current["foregroundPID"] == session.app.pid and all(state.get(k) for k in flags))

        wait_for(qualified, 8, "Owned Cocoa reference not ready")
        with (run / "transaction.log").open("w") as log:
            args = [sys.executable, str(tools.parent / "with_source.py"), "--helper", str(helper),
                    "--pid", str(session.app.pid), "--baseline", str(run / "transaction-private.plist"),
                    "--timeout", "110", "--", sys.executable, str(tools / "observe.py"),
                    str(run), str(session.app.pid), str(prepared / "capture")]
            session.transaction = subprocess.Popen(args, stdout=log, stderr=subprocess.STDOUT)
            wait_transaction(session)

    # Signals during cleanup are deferred by the same maintained source helper.
    sys.path.insert(0, str(tools.parent))
    from with_source import deferred_cleanup_signals
    try:
        return guarded(action, lambda: protected_cleanup(session.finish, deferred_cleanup_signals), receipt)
    finally:
        (run / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
        print(json.dumps({"ownedRunDirectory": str(run), "passed": receipt.get("passed", False)}))


def protected_cleanup(cleanup, signals):
    with signals():
        return cleanup()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--user-ready", action="store_true")
    parser.add_argument("--prepared", type=Path)
    args = parser.parse_args()
    if not args.user_ready:
        print("Plan only: user readiness is pending. No GUI, source or input action performed.")
        return 0
    if args.prepared is None:
        parser.error("--prepared requires a fresh, verified compile-only build")
    signal.signal(signal.SIGTERM, lambda *_: sys.exit(143))
    return 0 if execute(args.prepared.resolve())["passed"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
