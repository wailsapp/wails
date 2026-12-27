import unittest
from unittest import mock

import whose_turn
from whose_turn import CLOSING, CONFLICT, WAITING, decide

MAINTAINERS = {"boss", "taliesin-ai"}


def is_maintainer(user):
    return user in MAINTAINERS


def who(name, kind="User"):
    return {"login": name, "__typename": kind}


def review(name, state, at):
    return {"author": who(name), "state": state, "submittedAt": at}


def event(kind, label, at):
    return {"__typename": kind, "label": {"name": label}, "createdAt": at}


def item(author="ann", labels=(), comments=(), reviews=(), events=(),
         mergeable="MERGEABLE", draft=False, committed="2026-01-01"):
    return {
        "number": 1, "isDraft": draft, "mergeable": mergeable, "author": who(author),
        "labels": {"nodes": [{"name": name} for name in labels]},
        "comments": {"nodes": [{"author": who(a), "createdAt": t} for a, t in comments]},
        "reviews": {"nodes": list(reviews)},
        "commits": {"nodes": [{"commit": {"committedDate": committed}}]},
        "timelineItems": {"nodes": list(events)},
    }


def run(is_pr=True, **kwargs):
    return decide(item(**kwargs), is_pr, is_maintainer)


ASKED = [review("boss", "CHANGES_REQUESTED", "2026-02-01")]


class DecideTest(unittest.TestCase):
    def test_change_request_starts_the_clock(self):
        self.assertEqual(run(reviews=ASKED), [("add", WAITING)])

    def test_unreviewed_pr_is_left_alone(self):
        self.assertEqual(run(), [])

    def test_only_human_maintainers_start_the_clock(self):
        for name in ("stranger", "taliesin-ai"):
            self.assertEqual(run(reviews=[review(name, "CHANGES_REQUESTED", "2026-02-01")]), [])

    def test_later_approval_cancels_the_request(self):
        self.assertEqual(run(reviews=ASKED + [review("boss", "APPROVED", "2026-02-02")]), [])

    def test_author_reply_or_push_clears_the_label(self):
        events = [event("LabeledEvent", WAITING, "2026-02-01")]
        for kwargs in ({"comments": [("ann", "2026-02-03")]}, {"committed": "2026-02-03"}):
            self.assertEqual(
                run(labels=[WAITING, CLOSING], reviews=ASKED, events=events, **kwargs),
                [("remove", WAITING), ("remove", CLOSING)])

    def test_our_own_fix_commit_is_not_author_activity(self):
        pr = item(labels=[WAITING], events=[event("LabeledEvent", WAITING, "2026-02-01")])
        pr["commits"]["nodes"].append({"commit": {
            "committedDate": "2026-02-03", "messageHeadline": whose_turn.FIX_HEADLINE + ": x"}})
        self.assertEqual(decide(pr, True, is_maintainer), [])

    def test_someone_elses_comment_does_not_clear(self):
        self.assertEqual(run(labels=[WAITING], comments=[("bob", "2026-02-03")],
                             events=[event("LabeledEvent", WAITING, "2026-02-01")]), [])

    def test_manual_removal_is_respected(self):
        self.assertEqual(
            run(reviews=ASKED, events=[event("UnlabeledEvent", WAITING, "2026-02-02")]), [])

    def test_conflicts(self):
        self.assertEqual(run(mergeable="CONFLICTING"), [("add", CONFLICT)])
        self.assertEqual(run(mergeable="CONFLICTING", labels=[CONFLICT]), [])
        self.assertEqual(run(labels=[CONFLICT, CLOSING]),
                         [("remove", CONFLICT), ("remove", CLOSING)])
        self.assertEqual(run(mergeable="UNKNOWN", labels=[CONFLICT]), [])

    def test_a_promise_to_rebase_keeps_the_conflict_label(self):
        self.assertEqual(run(mergeable="CONFLICTING", labels=[CONFLICT],
                             comments=[("ann", "2026-02-03")]), [])

    def test_drafts_and_maintainer_prs_get_no_clock(self):
        self.assertEqual(run(mergeable="CONFLICTING", draft=True, reviews=ASKED), [])
        self.assertEqual(run(mergeable="CONFLICTING", author="boss"), [])

    def test_exempt_labels(self):
        for label in ("Security", "On Hold", "P0", "release-blocker", "regression"):
            self.assertEqual(run(mergeable="CONFLICTING", labels=[label], reviews=ASKED), [])

    def test_issue_reply_clears_the_label(self):
        self.assertEqual(
            run(is_pr=False, labels=[WAITING], comments=[("ann", "2026-02-03")],
                events=[event("LabeledEvent", WAITING, "2026-02-01")]),
            [("remove", WAITING)])


class ApplyTest(unittest.TestCase):
    def calls(self, verb, label):
        with mock.patch.object(whose_turn, "gh") as gh:
            whose_turn.apply("o/r", "7", verb, label)
        return [c.args for c in gh.call_args_list]

    def test_add(self):
        self.assertEqual(self.calls("add", WAITING),
                         [("api", "repos/o/r/issues/7/labels", "-f", f"labels[]={WAITING}")])

    def test_remove_encodes_the_name(self):
        self.assertEqual(self.calls("remove", CLOSING),
                         [("api", "-X", "DELETE", "repos/o/r/issues/7/labels/closing%20soon")])

    def test_conflict_is_explained_once(self):
        label, comment = self.calls("add", CONFLICT)
        self.assertIn(f"labels[]={CONFLICT}", label)
        self.assertEqual(comment[:3], ("api", "repos/o/r/issues/7/comments", "-f"))
        self.assertIn("github.com/o/r/blob/master/", comment[3])


if __name__ == "__main__":
    unittest.main()
