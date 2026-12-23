import json
import pathlib
import tempfile
import unittest
from unittest.mock import patch

from observation_ready import PREFIX, find_ready, wait_ready


def marker(pid=12, nonce="new", start=34):
    return PREFIX + json.dumps({"pid": pid, "nonce": nonce, "start_ns": start}) + "\n"


class ObservationReadyTests(unittest.TestCase):
    def test_exact_process_and_fresh_nonce_only(self):
        stale = marker(nonce="old") + marker(pid=99)
        self.assertIsNone(find_ready(stale, 12, "new"))
        self.assertEqual(find_ready(stale + marker(), 12, "new")["start_ns"], 34)

    def test_partial_line_cannot_release_wait(self):
        self.assertIsNone(find_ready(marker().rstrip("\n"), 12, "new"))

    def test_duplicates_and_invalid_owned_timestamp_fail(self):
        with self.assertRaisesRegex(ValueError, "duplicate"):
            find_ready(marker() + marker(), 12, "new")
        for value in (0, True, "34"):
            with self.subTest(value=value), self.assertRaises(ValueError):
                find_ready(marker(start=value), 12, "new")
        with self.assertRaises(ValueError):
            find_ready(marker(), 12, "")

    def test_liveness_checked_before_readiness(self):
        class Exited:
            pid = 12
            def poll(self):
                return 1
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "log"
            path.write_text(marker())
            with self.assertRaisesRegex(RuntimeError, "exited"):
                wait_ready(Exited(), path, "new")

    def test_stale_file_expires_without_extending_deadline(self):
        class Live:
            pid = 12
            def poll(self):
                return None
        with tempfile.TemporaryDirectory() as directory:
            path = pathlib.Path(directory) / "log"
            path.write_text(marker(nonce="old"))
            now = [0.0]
            def sleep(seconds):
                now[0] += seconds
            with patch("observation_ready.time.monotonic", side_effect=lambda: now[0]), \
                    patch("observation_ready.time.sleep", side_effect=sleep):
                with self.assertRaises(TimeoutError):
                    wait_ready(Live(), path, "new", timeout=10)
            self.assertEqual(now[0], 10)


if __name__ == "__main__":
    unittest.main()
