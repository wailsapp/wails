import os
import subprocess
import tempfile
import unittest
from unittest import mock

import retire_files

OLD = "v3/UNRELEASED_CHANGELOG.md"


def git(*args):
    return subprocess.run(["git", *args], check=True, capture_output=True, text=True).stdout.strip()


def write(path, text):
    os.makedirs(os.path.dirname(path) or ".", exist_ok=True)
    with open(path, "w") as f:
        f.write(text)


def commit_all(message):
    git("add", "-A")
    git("commit", "-qm", message)
    return git("rev-parse", "HEAD")


class RetireTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.addCleanup(os.chdir, os.getcwd())
        os.chdir(tmp.name)
        git("init", "-q", "-b", "master")
        git("config", "user.name", "t")
        git("config", "user.email", "t@example.com")
        git("config", "commit.gpgsign", "false")
        write(OLD, "notes\n")
        write("code.go", "a\n")
        self.start = commit_all("start")
        git("rm", "-q", OLD)
        self.base = commit_all("remove changelog")

    def pr(self, **files):
        git("checkout", "-q", "-B", "pr", self.start)
        for path, text in files.items():
            write({"log": OLD, "code": "code.go"}[path], text)
        return commit_all("pr")

    def test_fixes_a_pr_blocked_only_by_the_removed_file(self):
        head = self.pr(log="notes\nmine\n", code="b\n")
        oid = retire_files.commit(self.base, head, *retire_files.plan(self.base, head))
        self.assertEqual(git("ls-tree", "-r", "--name-only", oid), "code.go")
        self.assertEqual(git("show", f"{oid}:code.go"), "b")
        self.assertEqual(git("log", "-1", "--format=%P", oid), f"{head} {self.base}")

    def test_other_conflicts_are_left_to_the_author(self):
        head = self.pr(log="mine\n", code="theirs\n")
        git("checkout", "-q", "master")
        write("code.go", "ours\n")
        self.assertIsNone(retire_files.plan(commit_all("base change"), head))

    def test_untouched_pr_is_ignored(self):
        self.assertIsNone(retire_files.plan(self.base, self.pr(code="b\n")))

    def test_file_still_on_base_is_kept(self):
        head = self.pr(log="mine\n")
        self.assertIsNone(retire_files.plan(self.start, head))

    def test_push_advances_the_branch_and_never_overwrites(self):
        head = self.pr(log="notes\nmine\n")
        remote = os.path.abspath("remote.git")
        git("init", "-q", "--bare", remote)
        git("push", "-q", remote, f"{head}:refs/heads/fix")
        fixed = retire_files.commit(self.base, head, *retire_files.plan(self.base, head))
        retire_files.push(remote, "fix", fixed, "token")
        self.assertEqual(git("-C", remote, "rev-parse", "fix"), fixed)
        other = git("commit-tree", f"{head}^{{tree}}", "-p", head, "-m", "author moved on")
        with self.assertRaises(RuntimeError):
            retire_files.push(remote, "fix", other, "token")
        self.assertEqual(git("-C", remote, "rev-parse", "fix"), fixed)

    def test_removed_text_is_quoted(self):
        head = self.pr(log="notes\n- Fixed @someone's bug\n")
        self.assertIn("~~~~\n- Fixed @someone's bug\n~~~~",
                      retire_files.removed_text(self.base, head, [OLD]))

    def test_our_own_long_lived_branches_are_protected(self):
        for branch in ("master", "releases/v3"):
            self.assertTrue(retire_files.protected("o/r", "o/r", branch))
        self.assertFalse(retire_files.protected("o/r", "fork/r", "master"))
        self.assertFalse(retire_files.protected("o/r", "o/r", "fix/thing"))


class RoutingTest(unittest.TestCase):
    def run_main(self, dry_run, token, only="", **overrides):
        pr = {"number": 1, "baseRefName": "master", "headRefName": "fix", "headRefOid": "abc",
              "maintainerCanModify": True, "headRepository": {"nameWithOwner": "fork/r"},
              **overrides}
        env = {"GITHUB_REPOSITORY": "o/r", "DRY_RUN": dry_run, "PUSH_TOKEN": token, "ONLY_PR": only}
        with mock.patch.dict(os.environ, env), \
                mock.patch.object(retire_files, "fetch", return_value=[pr]), \
                mock.patch.object(retire_files, "git"), \
                mock.patch.object(retire_files, "plan", return_value=("tree", [OLD])), \
                mock.patch.object(retire_files, "commit", return_value="new"), \
                mock.patch.object(retire_files, "removed_text", return_value=""), \
                mock.patch.object(retire_files, "gh") as gh, \
                mock.patch.object(retire_files, "push") as push, \
                mock.patch("builtins.print") as out:
            retire_files.main()
        return out.call_args_list[0].args[0], push, gh

    def test_outcomes_that_must_not_push(self):
        for args, kwargs, outcome in (
                (("true", "t"), {}, "would fix"),
                (("false", ""), {}, "no PUSH_TOKEN"),
                (("false", "t"), {"maintainerCanModify": False}, "cannot push"),
                (("false", "t"), {"headRepository": None}, "cannot push")):
            line, push, gh = self.run_main(*args, **kwargs)
            self.assertEqual(line, f"{outcome} pr #1")
            push.assert_not_called()
            gh.assert_not_called()

    def test_only_pr_limits_the_run(self):
        line, push, _ = self.run_main("false", "t", only="1")
        self.assertEqual(line, "fixed pr #1")
        push.assert_called_once()
        with self.assertRaises(SystemExit):
            self.run_main("false", "t", only="2")

    def test_live_run_pushes_to_the_fork_and_comments(self):
        line, push, gh = self.run_main("false", "t")
        self.assertEqual(line, "fixed pr #1")
        push.assert_called_once_with("https://github.com/fork/r.git", "fix", "new", "t")
        self.assertIn("repos/o/r/issues/1/comments", gh.call_args.args)


if __name__ == "__main__":
    unittest.main()
