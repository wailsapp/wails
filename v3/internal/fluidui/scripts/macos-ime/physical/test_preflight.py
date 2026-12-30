import contextlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import build
import run
import session


class Process:
    def __init__(self, name, owner):
        self.name, self.owner = name, owner
        self.pid = 42
        self.returncode = None

    def poll(self):
        return self.returncode

    def terminate(self):
        self.owner.events.append("terminate-" + self.name)
        self.returncode = 0

    def wait(self, timeout):
        if self.name == "transaction" and self.owner.transaction_timeout:
            raise subprocess.TimeoutExpired("owned transaction", timeout)
        if self.name == "holder" and (self.owner.directory / "restore-request.json").exists():
            self.owner.events.append("restore")
            self.owner.assertIsNone(self.owner.app.poll(), "fixture must remain alive for restoration")
            self.owner.current = 10
            (self.owner.directory / "foreground-restoration.json").write_text(json.dumps({
                "exactOriginalWindowRestored": not self.owner.restore_failure,
                "selectedSourceRestored": True}))
        self.returncode = 0
        return 0


class CleanupTests(unittest.TestCase):
    def setUp(self):
        self.reset_fixture()

    def reset_fixture(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.directory = Path(self.temp.name)
        self.events = []
        self.current = 42
        self.source_ok = self.identity_ok = True
        self.transaction_timeout = self.restore_failure = False
        self.app = Process("app", self)
        self.holder = Process("holder", self)
        self.transaction = None

    def finish(self):
        initial = {"foregroundPID": 10, "selected": {"id": "original"}, "sources": [],
                   "keyboardLayoutID": "layout", "preferencesAnyHost": {}, "preferencesCurrentHost": {}}
        def read():
            return dict(initial, foregroundPID=self.current,
                        preferencesCurrentHost={} if self.source_ok else {"independent": True})
        control = session.Session(self.directory, initial, read, lambda _: self.identity_ok)
        control.app, control.holder, control.transaction = self.app, self.holder, self.transaction
        control.sleep = lambda _: None
        return control.finish()

    def test_normal_restores_before_terminating_fixture(self):
        self.transaction = Process("transaction", self)
        result = self.finish()
        self.assertTrue(result["passed"])
        self.assertEqual(self.events, ["terminate-transaction", "restore", "terminate-app"])
        self.assertEqual(len(result["afterExitChecks"]), 5)

    def test_outer_exceptions_all_use_same_cleanup(self):
        for phase in ("prelaunch", "holder", "postlaunch", "qualification", "transaction", "report"):
            with self.subTest(phase=phase):
                self.reset_fixture()
                if phase in ("prelaunch", "holder"):
                    self.app = None
                    self.current = 10
                if phase == "prelaunch":
                    self.holder = None
                if phase == "transaction":
                    self.transaction = Process("transaction", self)
                receipt = {}

                def fail():
                    raise RuntimeError(phase)

                session.guarded(fail, self.finish, receipt)
                self.assertFalse(receipt["passed"])
                self.assertTrue(receipt["cleanup"]["passed"])
                if self.app is not None:
                    self.assertLess(self.events.index("restore"), self.events.index("terminate-app"))

    def test_external_foreground_is_preserved_without_activation(self):
        self.current = 99
        result = self.finish()
        self.assertTrue(result["externalForegroundPreserved"])
        self.assertFalse(result["passed"])
        self.assertEqual(self.current, 99)
        self.assertNotIn("restore", self.events)
        self.assertTrue(result["ownedAppExited"])
        self.assertTrue(result["ownedHolderExited"])

    def test_observed_foreground_drift_is_not_forgotten(self):
        (self.directory / "guard-failure.json").write_text("{}")
        self.assertTrue(self.finish()["externalForegroundPreserved"])
        self.assertNotIn("restore", self.events)

    def test_foreground_guard_failure_interrupts_transaction_wait(self):
        control = session.Session(self.directory, {}, lambda: {}, lambda _: True)
        control.holder = self.holder
        control.transaction = Process("transaction", self)
        (self.directory / "guard-failure.json").write_text("{}")
        with self.assertRaisesRegex(RuntimeError, "stop physical control"):
            run.wait_transaction(control)

    def test_source_identity_and_restoration_failures_preserve_recovery(self):
        for failure in ("source", "identity", "restoration", "transaction-timeout"):
            with self.subTest(failure=failure):
                self.reset_fixture()
                self.source_ok = failure != "source"
                self.identity_ok = failure != "identity"
                self.restore_failure = failure == "restoration"
                if failure == "transaction-timeout":
                    self.transaction = Process("transaction", self)
                    self.transaction_timeout = True
                result = self.finish()
                self.assertTrue(result["recoveryRequired"])
                self.assertFalse(result["passed"])
                self.assertIsNone(self.app.poll())
                self.assertNotIn("terminate-app", self.events)

    def test_cleanup_runs_for_interrupts_and_reports_its_own_exception(self):
        for error in (KeyboardInterrupt(), SystemExit(143)):
            with self.subTest(error=type(error).__name__):
                calls = []
                def fail():
                    raise error
                receipt = session.guarded(fail, lambda: calls.append("cleanup") or {"passed": True}, {})
                self.assertEqual(calls, ["cleanup"])
                self.assertFalse(receipt["passed"])
        def fail_cleanup():
            raise RuntimeError("cleanup unavailable")
        self.assertFalse(session.guarded(lambda: None, fail_cleanup, {})["passed"])


class PreflightTests(unittest.TestCase):
    def test_failed_build_receipt_cannot_start_platform_preflight(self):
        with tempfile.TemporaryDirectory() as directory, \
                patch.object(run.subprocess, "check_output", side_effect=AssertionError("must not query")):
            prepared = Path(directory)
            (prepared / "build-receipt.json").write_text(json.dumps({"passed": False}))
            with self.assertRaisesRegex(RuntimeError, "no launch"):
                run.execute(prepared)

    def test_default_command_performs_no_platform_operations(self):
        with patch.object(sys, "argv", ["run.py"]), contextlib.redirect_stdout(io.StringIO()), \
                patch.object(run.subprocess, "Popen", side_effect=AssertionError("must not launch")), \
                patch.object(run.subprocess, "check_output", side_effect=AssertionError("must not query")):
            self.assertEqual(run.main(), 0)

    def test_compile_recipe_uses_explicit_targets_without_launching_helpers(self):
        calls = []
        def compile_only(args, **unused):
            calls.append(args)
            self.assertEqual(args[0], "/usr/bin/xcrun")
            self.assertIn(args[1], ("swiftc", "clang", "vtool"))
            if "-o" in args:
                Path(args[args.index("-o") + 1]).write_bytes(b"compiled fixture")
            output = "platform MACOS\nminos 14.0\n" if args[1] == "vtool" else ""
            return subprocess.CompletedProcess(args, 0, output)
        with tempfile.TemporaryDirectory() as directory, \
                patch.object(build.subprocess, "run", side_effect=compile_only):
            output = Path(directory) / "new-build"
            build.build(output)
            receipt = json.loads((output / "build-receipt.json").read_text())
        self.assertTrue(receipt["passed"])
        self.assertEqual(receipt["bundleMinimumOS"], "14.0")
        self.assertEqual(receipt["applicationsLaunched"], 0)
        for args in calls:
            if args[1] != "vtool":
                self.assertEqual(args[args.index("-target") + 1], "arm64-apple-macos14.0")

    def test_controller_pumps_runloop_instead_of_sleeping(self):
        source = Path(__file__).with_name("foreground.swift").read_text()
        self.assertNotIn("Thread.sleep", source)
        self.assertGreaterEqual(source.count("RunLoop.main.run"), 3)


if __name__ == "__main__":
    unittest.main()
