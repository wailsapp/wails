import importlib.util
import os
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch


spec = importlib.util.spec_from_file_location("push_main", Path(__file__).with_name("push-main.py"))
push = importlib.util.module_from_spec(spec)
spec.loader.exec_module(push)


class PushMainTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        base = Path(self.temp.name)
        self.remote, self.repo = base / "remote.git", base / "repo"
        subprocess.run(["git", "init", "--bare", "-q", str(self.remote)], check=True)
        subprocess.run(["git", "init", "-q", "-b", "main", str(self.repo)], check=True)
        push.git(self.repo, "config", "user.name", "Test")
        push.git(self.repo, "config", "user.email", "test@localhost")
        push.git(self.repo, "remote", "add", "origin", str(self.remote))
        self.commit("initial")
        push.git(self.repo, "push", "-u", "origin", "main")
        self.allowed = patch.object(push, "ALLOWED_REMOTES", {str(self.remote)})
        self.auth = patch.object(push, "push_environment", return_value=dict(os.environ))
        self.allowed.start()
        self.auth.start()
        self.addCleanup(self.allowed.stop)
        self.addCleanup(self.auth.stop)

    def commit(self, text):
        (self.repo / "code.txt").write_text(text)
        push.git(self.repo, "add", "code.txt")
        push.git(self.repo, "commit", "-qm", text)

    def test_pushes_and_verifies_clean_commit(self):
        self.commit("validated")
        expected = push.git(self.repo, "rev-parse", "HEAD")
        self.assertEqual(push.push_main(self.repo), expected)
        self.assertEqual(push.git(self.remote, "rev-parse", "main"), expected)

    def test_refuses_untracked_work_and_wrong_branch(self):
        (self.repo / "unfinished.txt").write_text("unfinished")
        with self.assertRaisesRegex(RuntimeError, "dirty"):
            push.push_main(self.repo)
        (self.repo / "unfinished.txt").unlink()
        push.git(self.repo, "switch", "-c", "feature")
        with self.assertRaisesRegex(RuntimeError, "main branch"):
            push.push_main(self.repo)

    def test_refuses_remote_ahead_without_changing_it(self):
        original = push.git(self.repo, "rev-parse", "HEAD")
        self.commit("remote update")
        remote_head = push.git(self.repo, "rev-parse", "HEAD")
        push.git(self.repo, "push", "origin", "main")
        push.git(self.repo, "reset", "--hard", original)  # Isolated test checkout only.
        self.commit("different local work")
        with self.assertRaisesRegex(RuntimeError, "behind or diverged"):
            push.push_main(self.repo)
        self.assertEqual(push.git(self.remote, "rev-parse", "main"), remote_head)

    def test_refuses_unapproved_push_destination(self):
        push.git(self.repo, "remote", "set-url", "--push", "origin", "https://example.com/other.git")
        with self.assertRaisesRegex(RuntimeError, "fetch and push"):
            push.push_main(self.repo)


if __name__ == "__main__":
    unittest.main()
