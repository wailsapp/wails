"""All-path cleanup for the physical IME control; never restore external focus."""
import json
import time


def same_source(a, b):
    return (a["selected"]["id"] == b["selected"]["id"] and
            {s["id"]: s["enabled"] for s in a["sources"]} ==
            {s["id"]: s["enabled"] for s in b["sources"]} and
            all(a[k] == b[k] for k in (
                "keyboardLayoutID", "preferencesAnyHost", "preferencesCurrentHost")))


def stop(process, timeout):
    if process is not None and process.poll() is None:
        process.terminate()
        process.wait(timeout=timeout)


class Session:
    def __init__(self, run, initial, read, owns):
        self.run, self.initial, self.read, self.owns = run, initial, read, owns
        self.app = self.holder = self.transaction = None
        self.sleep = time.sleep

    def restore_foreground(self):
        if self.holder is None or self.holder.poll() is not None:
            raise RuntimeError("Foreground controller unavailable; preserve fixture")
        request = self.run / "restore-request.json"
        request.write_text(json.dumps({"ownedPID": self.app.pid, "sourceTransactionRestored": True}))
        self.holder.wait(timeout=8)
        proof = json.loads((self.run / "foreground-restoration.json").read_text())
        if self.holder.returncode != 0 or not all(proof.get(key) is True for key in (
            "exactOriginalWindowRestored", "selectedSourceRestored"
        )):
            raise RuntimeError("Original opaque foreground restoration failed; preserve fixture")
        return proof

    def finish_fixture(self, current, result):
        if not self.owns(self.app.pid):
            raise RuntimeError("Owned fixture identity changed; refuse restoration/termination")
        if (self.run / "guard-failure.json").exists() or current["foregroundPID"] not in (
            self.initial["foregroundPID"], self.app.pid
        ):
            result["externalForegroundPreserved"] = True
            result["errors"].append("External foreground changed; no activation requested")
        else:
            result["foregroundRestoration"] = self.restore_foreground()
        # Keep the fixture alive until source rollback and restoration decision.
        if self.app.poll() is None:
            if not self.owns(self.app.pid):
                raise RuntimeError("Fixture identity changed before termination")
            stop(self.app, 5)

    def after_exit_checks(self):
        checks = []
        for _ in range(5):
            try:
                current = self.read()
                check = {"foregroundRestored": current["foregroundPID"] == self.initial["foregroundPID"],
                         "sourcePrivateRestored": same_source(self.initial, current)}
            except Exception as error:
                check = {"foregroundRestored": False, "sourcePrivateRestored": False,
                         "error": type(error).__name__}
            checks.append(check)
            self.sleep(.15)
        return checks

    def finish(self):
        result = {"passed": False, "errors": []}
        try:
            # SIGTERM lets the maintained source runner finish its own rollback.
            stop(self.transaction, 10)
            current = self.read()
            if not same_source(self.initial, current):
                raise RuntimeError("Source/private baseline differs; preserve fixture and recovery journal")
            if self.app is not None:
                self.finish_fixture(current, result)
            stop(self.holder, 3)
        except Exception as error:
            result["errors"].append(str(error))
            result["recoveryRequired"] = True
            # Retain app/controller and journal when safe rollback is unproved.
            if self.app is None:
                try:
                    stop(self.holder, 3)
                except Exception as cleanup_error:
                    result["errors"].append(str(cleanup_error))
        result["afterExitChecks"] = self.after_exit_checks()
        result["ownedAppExited"] = self.app is None or self.app.poll() is not None
        result["ownedHolderExited"] = self.holder is None or self.holder.poll() is not None
        result["ownedTransactionExited"] = self.transaction is None or self.transaction.poll() is not None
        result["passed"] = (not result["errors"] and all(result[key] for key in (
            "ownedAppExited", "ownedHolderExited", "ownedTransactionExited"
        )) and all(check.get("foregroundRestored") and check.get("sourcePrivateRestored")
                   for check in result["afterExitChecks"]))
        return result


def guarded(action, cleanup, receipt):
    try:
        action()
        receipt["actionPassed"] = True
    except (Exception, KeyboardInterrupt, SystemExit) as error:
        receipt["actionPassed"] = False
        receipt["error"] = str(error)
    finally:
        try:
            receipt["cleanup"] = cleanup()
        except Exception as error:
            receipt["cleanup"] = {"passed": False, "error": str(error)}
        receipt["passed"] = receipt.get("actionPassed", False) and receipt["cleanup"]["passed"]
    return receipt
