"""Cleanup and ownership regressions; no simulator or application is launched."""
import argparse
import contextlib
import io
import json
from pathlib import Path
import signal
import tempfile
import unittest
from unittest.mock import Mock, patch

import run as probe


class OwnedSimulatorTests(unittest.TestCase):
    def test_active_existing_device_stops_before_any_mutation(self):
        with patch.object(probe, "inventory", return_value={"existing": {"state": "Booted"}}), \
             patch.object(probe, "create_server") as server:
            with self.assertRaisesRegex(RuntimeError, "existing simulator"):
                probe.execute(argparse.Namespace())
            server.assert_not_called()

    def test_vanished_test_process_does_not_interrupt_cleanup(self):
        process = Mock(pid=123)
        process.poll.return_value = None
        with patch.object(probe.os, "killpg", side_effect=ProcessLookupError):
            probe.terminate_owned(process)
        process.wait.assert_not_called()

    def test_build_failure_closes_server_even_if_shutdown_fails(self):
        self.run_failure(build_error=RuntimeError("compile failed"), shutdown_error=RuntimeError("shutdown failed"))

    def test_boot_interrupt_deletes_only_journalled_owned_device(self):
        self.run_failure(boot_error=KeyboardInterrupt("interrupted"))

    def run_failure(self, build_error=None, shutdown_error=None, boot_error=None):
        original = {"original-device": {"name": "Untouched", "state": "Shutdown"}}
        owned = "12345678-1234-5678-1234-567812345678"
        server = Mock()
        server.shutdown.side_effect = shutdown_error
        thread = Mock()
        thread.is_alive.return_value = True
        with tempfile.TemporaryDirectory() as directory:
            args = argparse.Namespace(runtime="installed", device_type="phone", case="light",
                                      output=Path(directory) / "new-output", web_root=Path(directory))
            with contextlib.ExitStack() as stack:
                stack.enter_context(patch.object(probe, "inventory", side_effect=[original, original]))
                stack.enter_context(patch.object(probe, "safari_path", return_value=Path("MobileSafari.app")))
                stack.enter_context(patch.object(probe, "create_server", return_value=server))
                stack.enter_context(patch.object(probe.threading, "Thread", return_value=thread))
                stack.enter_context(patch.object(probe.signal, "signal", return_value=signal.SIG_DFL))
                stack.enter_context(patch.object(probe, "build_runner", side_effect=build_error,
                                                return_value=(Path("runner"), Path("config"))))
                stack.enter_context(patch.object(probe, "capture", return_value=owned))
                commands = stack.enter_context(patch.object(probe, "run", side_effect=[boot_error, None]))
                shutdown = stack.enter_context(patch.object(probe.subprocess, "run"))
                stack.enter_context(contextlib.redirect_stdout(io.StringIO()))
                self.assertEqual(probe.execute(args), 1)
            report = json.loads((args.output / "report.json").read_text())
            self.assertTrue(report["originalDevicesUnchanged"])
            self.assertFalse(report["success"])
            server.server_close.assert_called_once()
            thread.join.assert_called_once()
            if boot_error is not None:
                journal = json.loads((args.output / "owned-device.json").read_text())
                self.assertEqual(journal["ownedUDID"], owned)
                self.assertEqual(commands.call_args_list[-1].args[0], ["xcrun", "simctl", "delete", owned])
                self.assertEqual(shutdown.call_args.args[0], ["xcrun", "simctl", "shutdown", owned])
            else:
                commands.assert_not_called()
                shutdown.assert_not_called()


if __name__ == "__main__":
    unittest.main()
