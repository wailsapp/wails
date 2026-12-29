"""Real Git histories with fixture GitHub responses; never publish anything."""
import importlib.util
import json
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

SPEC = importlib.util.spec_from_file_location('changelog', Path(__file__).with_name('generate-release-changelog.py'))
MODULE = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(MODULE)


class Generation(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        (self.root / 'v3').mkdir()
        self.git('init', '-q', '-b', 'master')
        self.git('config', 'user.name', 'Fixture')
        self.git('config', 'user.email', 'fixture@example.invalid')
        self.start = self.commit('baseline')
        self.git('tag', 'v3.0.0')
        self.repo = 'fixture/private'
        self.responses = {}
        self.requests = []

    def git(self, *args):
        return MODULE.git(self.root, *args)

    def commit(self, message):
        self.git('commit', '-q', '--allow-empty', '-m', message)
        return self.git('rev-parse', 'HEAD')

    def pr(self, number, sha, title='fix: Correct window size', **extra):
        pr = {'number': number, 'merge_commit_sha': sha, 'merged_at': '2026-10-31T00:00:00Z',
              'title': title, 'base': {'repo': {'full_name': self.repo}},
              'user': {'login': 'fixture'}, 'labels': [], **extra}
        self.responses.setdefault(f'repos/{self.repo}/pulls?state=closed&per_page=100', []).append(pr)
        self.responses[f'repos/{self.repo}/pulls/{number}/files?per_page=100'] = [{'filename': 'v3/pkg/application/window.go'}]
        return pr

    def api(self, endpoint):
        self.requests.append(endpoint)
        return self.responses.get(endpoint, [])

    def generate(self, **kwargs):
        return MODULE.generate(self.root, self.repo, api=self.api, **kwargs)

    def notes(self):
        return (self.root / 'v3/release_changelog.md').read_text()

    def test_nightly_and_stable_have_different_boundaries(self):
        first = self.commit('squashed fix')
        self.pr(1, first)
        self.git('tag', 'v3.1.0-nightly.20261030')
        second = self.commit('feature')
        self.pr(2, second, 'feat(window): Add a feature')
        nightly = self.generate()
        self.assertEqual([e['number'] for e in nightly['entries']], [2])
        fortnightly = self.generate(channel='fortnightly')
        self.assertEqual([e['number'] for e in fortnightly['entries']], [1, 2])
        self.assertEqual(fortnightly['baseline'], self.start)
        explicit = self.generate(version='v3.1.1')
        self.assertEqual(explicit['entries'], fortnightly['entries'])
        self.assertIn('## Added', self.notes())
        self.assertIn('## Fixed', self.notes())
        self.assertNotIn('fix:', self.notes())

    def test_real_merge_rebase_duplicates_open_late_and_foreign_prs(self):
        self.git('switch', '-q', '-c', 'feature')
        feature = self.commit('branch feature')
        self.git('switch', '-q', 'master')
        self.git('merge', '-q', '--no-ff', 'feature', '-m', 'merge feature')
        merge = self.git('rev-parse', 'HEAD')
        pr = self.pr(2, merge, 'feat: Add feature')
        self.responses[f'repos/{self.repo}/pulls?state=closed&per_page=100'].append(pr)
        rebase_first = self.commit('rebased first')
        rebase_last = self.commit('rebased last')
        rebased = self.pr(3, rebase_last)
        self.responses[f'repos/{self.repo}/pulls?state=closed&per_page=100'].append(rebased)
        self.pr(4, rebase_first, merged_at=None)
        self.pr(5, rebase_first, merge_commit_sha='f' * 40)
        self.pr(6, rebase_first, base={'repo': {'full_name': 'other/repo'}})
        receipt = self.generate()
        self.assertEqual([e['number'] for e in receipt['entries']], [2, 3])
        self.assertEqual(self.notes().count('/pull/2)'), 1)
        self.assertEqual(receipt['target'], rebase_last)

    def test_category_overrides_internal_v2_and_empty_notes(self):
        sha = self.commit('many associations')
        self.pr(1, sha, 'chore: release bookkeeping')
        self.pr(2, sha, 'fix: v2-only bug')
        self.responses[f'repos/{self.repo}/pulls/2/files?per_page=100'] = [{'filename': 'v2/file.go'}]
        self.pr(3, sha, 'fix: hidden', labels=[{'name': 'skip-changelog'}])
        receipt = self.generate()
        self.assertEqual(receipt['entries'], [])
        self.assertEqual(receipt['skipped_prs'], [1, 2, 3])
        self.assertEqual(self.notes(), '# Unreleased Changes\n\n')
        self.pr(4, sha, 'chore: Fix a vulnerability', labels=[{'name': 'changelog:security'}])
        self.assertEqual(self.generate()['entries'][0]['section'], 'Security')

    def test_snapshot_mismatch_nonancestor_and_missing_baseline_fail(self):
        sha = self.commit('fix')
        with self.assertRaisesRegex(ValueError, 'tested HEAD'):
            self.generate(target=self.start)
        self.git('tag', '-d', 'v3.0.0')
        with self.assertRaisesRegex(ValueError, 'bootstrap'):
            self.generate()
        self.assertEqual(self.generate(since=self.start)['target'], sha)
        self.git('switch', '-q', '--orphan', 'unrelated')
        unrelated = self.commit('unrelated')
        with self.assertRaises(subprocess.CalledProcessError):
            self.generate(since=sha)
        self.assertNotEqual(unrelated, sha)

    def test_api_failures_and_invalid_payloads_do_not_write_notes(self):
        sha = self.commit('fix')
        self.pr(1, sha)
        def failure(endpoint):
            raise subprocess.CalledProcessError(1, ['gh', 'api', endpoint])
        with self.assertRaises(subprocess.CalledProcessError):
            MODULE.generate(self.root, self.repo, api=failure)
        self.assertFalse((self.root / 'v3/release_changelog.md').exists())
        self.pr(2, sha, labels=[{'name': 'changelog:fixed'}, {'name': 'changelog:added'}])
        with self.assertRaisesRegex(ValueError, 'conflicting'):
            self.generate()
        self.assertFalse((self.root / 'v3/release_changelog.md').exists())

    def test_changed_files_limit_fails_closed(self):
        sha = self.commit('large PR')
        self.pr(1, sha)
        self.responses[f'repos/{self.repo}/pulls/1/files?per_page=100'] = [{'filename': 'README.md'}] * 3000
        with self.assertRaisesRegex(ValueError, 'limit'):
            self.generate()

    def test_changed_files_limit_with_a_v3_file_is_decided(self):
        sha = self.commit('large PR')
        self.pr(1, sha, 'feat: Add a toolkit')
        self.responses[f'repos/{self.repo}/pulls/1/files?per_page=100'] *= 3000
        self.assertEqual([entry['number'] for entry in self.generate()['entries']], [1])

    def test_render_escapes_html_and_newlines_and_is_repeatable(self):
        sha = self.commit('fix')
        self.pr(1, sha, 'fix: Correct <script>\n## injected heading')
        first = self.generate()
        notes = self.notes()
        self.assertIn('&lt;script&gt; ## injected heading', notes)
        self.assertEqual(self.generate(), first)
        self.assertEqual(self.notes(), notes)
        receipt = json.loads((self.root / 'v3/release_changelog.json').read_text())
        self.assertEqual(receipt, first)
        self.assertNotIn('UNRELEASED_CHANGELOG', self.git('status', '--porcelain'))

    def test_paginated_gh_command_reads_all_pages(self):
        with tempfile.TemporaryDirectory() as directory:
            executable = Path(directory) / 'gh'
            executable.write_text('#!/usr/bin/env python3\nimport json, sys\nassert "--paginate" in sys.argv and "--slurp" in sys.argv\nprint(json.dumps([[{"number": 1}], [{"number": 2}]]))\n')
            executable.chmod(0o755)
            before = os.environ['PATH']
            try:
                os.environ['PATH'] = directory + os.pathsep + before
                self.assertEqual(MODULE.github_pages('repos/fixture/private/example'), [{'number': 1}, {'number': 2}])
                executable.write_text('#!/usr/bin/env python3\nprint("[{\\\"message\\\": \\\"failure\\\"}]")\n')
                with self.assertRaises(ValueError):
                    MODULE.github_pages('repos/fixture/private/example')
            finally:
                os.environ['PATH'] = before

    def test_release_notes_description_and_all_categories(self):
        sha = self.commit('categorized PRs')
        for number, kind in enumerate(['feat', 'perf', 'fix', 'deprecate', 'remove', 'security'], 1):
            self.pr(number, sha, f'{kind}: Summary {number}')
        self.pr(7, sha, 'fix: Generic title', body='## Description\nIgnore this\n## Release notes\n<!-- ignored -->\n- Correct the user-visible failure.\n## Tests\nIgnore tests')
        receipt = self.generate()
        self.assertEqual({entry['section'] for entry in receipt['entries']}, set(MODULE.SECTIONS))
        self.assertIn('Correct the user-visible failure.', self.notes())
        self.assertNotIn('Generic title', self.notes())
        self.assertNotIn('Ignore tests', self.notes())

    def test_breaking_changes_come_first_and_once(self):
        sha = self.commit('breaking PRs')
        self.pr(1, sha, 'fix(mobile)!: Return browser launch errors')
        self.pr(2, sha, 'feat: Add a window option', labels=[{'name': 'Breaking-Change'}])
        self.pr(3, sha, 'fix: Change OpenURL', body='## Description\nx\n## Breaking changes\n<!-- what users must do -->\n- `OpenURL` returns an <error>.\n- Check it.\n## Tests\nIgnore')
        self.pr(4, sha, 'chore!: Require Go 1.25')
        self.pr(5, sha, 'fix: Not breaking', body='## Breaking changes\n<!-- what users must do -->\n\n## Tests\nx')
        self.pr(6, sha, 'fix: Says none', body='## Breaking changes\nNone.\n')
        self.pr(7, sha, 'fix!: Hidden', labels=[{'name': 'skip-changelog'}])
        template = Path(__file__).parents[2] / '.github/pull_request_template.md'
        self.pr(8, sha, 'fix: Untouched template', body=template.read_text())
        self.pr(9, sha, 'fix: Ticked', body=template.read_text().replace('- [ ] Breaking change', '- [x] Breaking change'))
        self.pr(10, sha, 'fix: Typed in a browser', body='## Breaking changes\r\nRename `Foo`.\r\n## Tests\r\nx')
        self.pr(11, sha, 'fix: Heading in a comment', body='## Breaking changes\n<!--\n## Example\n-->\n\n## Tests\nx')
        self.pr(12, sha, 'fix: Listed none', body='## Breaking changes\n- None.\n')
        self.pr(13, sha, 'fix: Plus none', body='## Breaking changes\n+ None.\n')
        self.pr(15, sha, 'fix: Nested none', body='## Breaking changes\n- + None.\n')
        self.pr(16, sha, 'fix: Fenced example', body='## Description\n```markdown\n## Breaking changes\nRename Foo.\n```\n')
        self.pr(17, sha, 'fix: Fenced note', body='## Breaking changes\n```text\n# Rename Foo to Bar.\n```\n## Tests\nx')
        self.pr(14, sha, 'fix: Numbered', body='## Breaking changes\n1. Rename `Foo`.\n2. Rebuild.\n')
        receipt = self.generate()
        self.assertEqual({e['number']: e.get('breaking') for e in receipt['entries']},
                         {1: '', 2: '', 3: '`OpenURL` returns an &lt;error&gt;. Check it.', 4: '', 5: None, 6: None, 8: None, 9: '',
                          10: 'Rename `Foo`.', 11: None, 12: None, 13: None, 14: 'Rename `Foo`. Rebuild.', 15: None, 16: None, 17: '# Rename Foo to Bar.'})
        self.assertEqual(receipt['skipped_prs'], [7])
        notes = self.notes()
        self.assertLess(notes.index('## Breaking Changes'), notes.index('## Fixed'))
        breaking = notes[notes.index('## Breaking Changes'):notes.index('## Fixed')]
        self.assertIn('- Return browser launch errors in [PR]', breaking)
        self.assertIn('- Change OpenURL in [PR](https://github.com/fixture/private/pull/3) by @fixture. '
                      '`OpenURL` returns an &lt;error&gt;. Check it.\n', breaking)
        self.assertIn('- Require Go 1.25 in [PR]', breaking)
        self.assertNotIn('## Added', notes)
        for number in (1, 2, 3, 4):
            self.assertEqual(notes.count(f'/pull/{number})'), 1)
        fixed = notes[notes.index('## Fixed'):]
        self.assertIn('Not breaking', fixed)
        self.assertIn('Says none', fixed)
        self.assertNotIn('Hidden', notes)

    def test_an_answer_that_nothing_breaks_can_give_a_reason(self):
        sha = self.commit('answers')
        answers = {
            # The answer of #6809, which was listed under Breaking Changes.
            1: ('feat: Add Element.Opacity', 'None. `WithOpacity` remains available with the same behaviour.', None),
            2: ('fix: Says no', 'No. Existing apps keep working.', None),
            3: ('fix: Says n/a', 'N/A!', None),
            4: ('fix: Says no breaking changes', 'No breaking changes.', None),
            5: ('fix: Two paragraphs', 'None.\n\nThe old option stays.', None),
            6: ('fix: No longer', 'No longer accepts `Foo`.', 'No longer accepts `Foo`.'),
            7: ('fix: None of them', 'None of the old names work.', 'None of the old names work.'),
            8: ('fix: An exception', 'None, except `Foo` is renamed.', 'None, except `Foo` is renamed.'),
            9: ('fix: A dash', 'None - rebuild the bindings.', 'None - rebuild the bindings.'),
            10: ('fix: Nonexistent', 'Nonexistent paths now fail.', 'Nonexistent paths now fail.'),
        }
        for number, (title, answer, _) in answers.items():
            self.pr(number, sha, title, body=f'## Breaking changes\n{answer}\n## Tests\nx')
        receipt = self.generate()
        self.assertEqual({e['number']: e.get('breaking') for e in receipt['entries']},
                         {number: note for number, (_, _, note) in answers.items()})
        notes = self.notes()
        added = notes[notes.index('## Added'):notes.index('## Fixed')]
        self.assertIn('- Add Element.Opacity in [PR](https://github.com/fixture/private/pull/1) by @fixture\n', added)
        breaking = notes[notes.index('## Breaking Changes'):notes.index('## Added')]
        self.assertNotIn('/pull/1)', breaking)
        self.assertIn('- No longer in [PR](https://github.com/fixture/private/pull/6) by @fixture. No longer accepts `Foo`.\n', breaking)

    def test_breaking_note_with_fences_comments_and_names(self):
        sha = self.commit('breaking notes')
        notes = {
            # A longer closing fence ends the block, a shorter one does not.
            1: ('```\n# Rename Foo.\n````\n', '# Rename Foo.'),
            2: ('````\n```\n# Rename Foo.\n````\n', '# Rename Foo.'),
            3: ('~~~\n# Rename Foo.\n~~~~\n', '# Rename Foo.'),
            # A comment in a fenced block is content, and a fence in a comment is not.
            4: ('```html\n<!-- wails -->\n```\n', '&lt;!-- wails --&gt;'),
            5: ('<!--\n```\n-->\nRename Foo.\n', 'Rename Foo.'),
            # A name is not a credit; a package and code stay as they are.
            6: ('Thanks @someone, use @wailsio/runtime and `@Input`.', 'Thanks &#64;someone, use @wailsio/runtime and <code>&#64;Input</code>.'),
            7: ('See [PR](https://github.com/fixture/private/pull/99).', 'See [PR] (https://github.com/fixture/private/pull/99).'),
            9: ('Use ``@Input`` or ``a ` @b``, @someone.', 'Use <code>&#64;Input</code> or <code>a &#96; &#64;b</code>, &#64;someone.'),
            13: ('Use \\`@someone\\` literally.', 'Use \\`&#64;someone\\` literally.'),
            14: ('Use \\\\`@Input`, @someone.', 'Use \\\\<code>&#64;Input</code>, &#64;someone.'),
            # A link becomes text with its address, code stays.
            15: ('See [guide](docs/a.md), ![image](a.png "A") and `[a](b)`.', 'See [guide] (docs/a.md), ![image] (a.png "A") and `[a](b)`.'),
            16: ('[Use `Foo[0]`](docs/a_(b(c)).md) [![x](y)](z)', '[Use `Foo[0]`] (docs/a_(b(c)).md) [![x] (y)] (z)'),
            17: ('![](migration.png)', '![] (migration.png)'),
            # Code stays as the author wrote it, also beside an escaped backtick.
            22: ('Remove `<!-- wails -->`, use `chan<- T` && ``a ` <b>``.<!-- x -->', 'Remove <code>&#60;&#33;&#45;&#45; wails &#45;&#45;&#62;</code>, use `chan<- T` &amp;&amp; ``a ` <b>``.'),
            23: ('\\``<b>` [a](b) `c`', '\\``<b>` [a] (b) `c`'),
            26: ('Rename Foo.<!-- x --> Keep <!-- and Bar.', 'Rename Foo. Keep &lt;!-- and Bar.'),
            24: ('A single ` tick <b>', 'A single ` tick &lt;b&gt;'),
            30: ('Remove `old\n#123 <!-- x -->\nnew`, caf\u00e9@someone.', 'Remove <code>old &#35;123 &#60;&#33;&#45;&#45; x &#45;&#45;&#62; new</code>, caf\u00e9&#64;someone.'),
            32: ('Remove `old\n#\u00a0x <!-- x -->\n    ## y` now.', 'Remove <code>old &#35; x &#60;&#33;&#45;&#45; x &#45;&#45;&#62; &#35;&#35; y</code> now.'),
            33: ('Write `[a@b](https://github.com/c)`.', 'Write <code>&#91;a&#64;b&#93;&#40;https&#58;&#47;&#47;github&#46;com&#47;c&#41;</code>.'),
            18: ('Rename Foo.\n  ## Notes\nNot this.', 'Rename Foo.'),
            19: ('Rename Foo.\n#\tNotes\nNot this.', 'Rename Foo.'),
            20: ('Rename Foo.\n##\nNot this.', 'Rename Foo.'),
            10: ('Move `## [Unreleased]` first.', 'Move <code>&#35;&#35; &#91;Unreleased&#93;</code> first.'),
            27: ('Move ## [Unreleased] first.', 'Move ## [Unreleased] first.'),
            29: ('Use \\\\`<!-- x -->` and `npm i @wailsio/runtime`.', 'Use \\\\<code>&#60;&#33;&#45;&#45; x &#45;&#45;&#62;</code> and `npm i @wailsio/runtime`.'),
        }
        for number, (text, _) in notes.items():
            self.pr(number, sha, 'fix: Change Foo', body=f'## Breaking changes\n{text}\n## Tests\nx')
        self.pr(8, sha, 'fix: Ticked example', body='## Description\n```markdown\n- [x] Breaking change\n```\n')
        # A block without a closing fence goes on to the end.
        self.pr(11, sha, 'fix: Open example', body='## Description\n```markdown\n- [x] Breaking change\n## Breaking changes\nRename Foo.')
        # A code span does not go past a heading.
        self.pr(28, sha, 'fix: Open backtick', body='Use `old\n## Breaking changes\n<!-- none -->\n## Tests\nUse `new`.')
        self.pr(25, sha, 'fix: Reference links', body='## Breaking changes\nSee [guide][G] and [other].\n## Links\n[g]:\n  https://wails.io/a\n[other]: b.md "B"\n[unused]: c.md')
        self.pr(21, sha, 'fix: Indented heading', body='  ##\tBreaking changes ##\nRename Foo.')
        self.pr(12, sha, 'fix: Open note', body='## Breaking changes\n```\n# Rename Foo.')
        receipt = self.generate()
        self.assertEqual({e['number']: e.get('breaking') for e in receipt['entries']},
                         {**{number: note for number, (_, note) in notes.items()}, 8: None, 11: None, 28: None, 12: '# Rename Foo.', 21: 'Rename Foo.',
                          25: 'See [guide][G] and [other]. [g]: https://wails.io/a [other]: b.md'})
        self.assertNotIn('## [Unreleased]', self.notes())
        self.assertIn('Move ## &#91;Unreleased] first.', self.notes())
        # A single backtick in the title does not take the link into the code of the note.
        self.pr(31, sha, 'fix!: Change ` and `Bar`', body='## Breaking changes\nUse `Foo`.')
        self.generate()
        self.assertIn('- Change ` and `Bar&#96; in [PR](', self.notes())
        # release.go leaves out each line with a comment mark.
        self.assertNotIn('<!--', self.notes())
        line = next(line for line in self.notes().splitlines() if 'pull/7)' in line)
        self.assertLess(line.index('pull/7)'), line.index('pull/99)'))

    def test_notes_that_github_refuses_stop_the_release(self):
        sha = self.commit('large')
        for number in (1, 2):
            self.pr(number, sha, 'fix!: Change Foo', body='## Breaking changes\n' + 'a' * 59_000)
        self.assertEqual(len(self.generate()['entries']), 2)
        self.pr(3, sha, 'fix!: Change Foo', body='## Breaking changes\n' + 'a' * 3_000)
        with self.assertRaisesRegex(ValueError, 'the limit is 120000'):
            self.generate()
        self.assertFalse((self.root / 'v3/release_changelog.md').exists())

    def test_renames_out_of_v3_still_count_as_v3_changes(self):
        sha = self.commit('move code')
        self.pr(1, sha, 'remove: Move legacy v3 tool out of the module')
        self.responses[f'repos/{self.repo}/pulls/1/files?per_page=100'] = [
            {'filename': 'tools/legacy.go', 'previous_filename': 'v3/legacy.go'}]
        self.assertEqual(self.generate()['entries'][0]['section'], 'Removed')

    def test_failed_regeneration_invalidates_previous_outputs(self):
        sha = self.commit('fix')
        self.pr(1, sha)
        self.generate()
        def failure(endpoint):
            raise RuntimeError('GitHub unavailable')
        with self.assertRaisesRegex(RuntimeError, 'unavailable'):
            MODULE.generate(self.root, self.repo, api=failure)
        self.assertFalse((self.root / 'v3/release_changelog.md').exists())
        self.assertFalse((self.root / 'v3/release_changelog.json').exists())

    def test_unreachable_tags_and_unrelated_tag_names_are_not_boundaries(self):
        sha = self.commit('fix')
        self.pr(1, sha)
        self.git('tag', 'v3.999.0-tui')
        self.git('tag', 'v3.not-a-release')
        self.assertEqual(self.generate(channel='fortnightly')['baseline_ref'], 'v3.0.0')
        self.assertEqual(self.generate()['baseline_ref'], 'v3.0.0')
        self.git('switch', '-q', '--orphan', 'other-history')
        self.commit('different repository history')
        self.git('tag', 'v3.999.0')
        self.git('switch', '-q', 'master')
        self.assertEqual(self.generate(channel='fortnightly')['baseline_ref'], 'v3.0.0')

    def test_a_tag_only_release_is_a_boundary(self):
        released = self.commit('fix')
        self.pr(1, released)
        self.git('switch', '-q', '--detach')
        self.commit('chore(v3): bump to v3.1.0 and update changelog')
        self.git('tag', 'v3.1.0')
        self.git('switch', '-q', 'master')
        later = self.commit('later fix')
        self.pr(2, later)
        for channel in ('fortnightly', 'nightly'):
            receipt = self.generate(channel=channel)
            self.assertEqual((receipt['baseline_ref'], receipt['baseline']), ('v3.1.0^', released))
            self.assertEqual([entry['number'] for entry in receipt['entries']], [2])
        # A newer reachable nightly is nearer still.
        self.git('tag', 'v3.2.0-nightly.20261201')
        self.assertEqual(self.generate()['baseline_ref'], 'v3.2.0-nightly.20261201')
        self.assertEqual(self.generate(channel='fortnightly')['baseline_ref'], 'v3.1.0^')
        # Only the release script's bump commit stands in for its parent.
        self.git('switch', '-q', '--detach', released)
        self.commit('some other commit')
        self.git('tag', 'v3.3.0')
        self.git('switch', '-q', 'master')
        self.assertEqual(self.generate(channel='fortnightly')['baseline_ref'], 'v3.1.0^')

    def test_cutover_preserves_pending_prose_only_in_its_release_range(self):
        sha = self.commit('pending fix')
        self.pr(1, sha, 'fix: A differently worded PR title')
        entry = {'number': 1, 'section': 'Fixed', 'title': 'Original approved pending entry',
                 'author': 'fixture', 'merge_commit': sha}
        seed = self.root / 'v3/tasks/release/changelog-migration.json'
        seed.parent.mkdir(parents=True)
        seed.write_text(json.dumps({'repository': self.repo, 'entries': [entry]}))
        receipt = self.generate()
        self.assertEqual(receipt['entries'], [entry])
        self.assertEqual(self.notes().count('Original approved pending entry'), 1)
        self.assertNotIn('differently worded', self.notes())
        self.assertEqual(MODULE.migrate_pending(self.root, 'other/repo', {sha}, []), [])
        # The entry keeps its prose and moves to the breaking changes.
        pulls = self.responses[f'repos/{self.repo}/pulls?state=closed&per_page=100']
        pulls[0]['body'] = '## Breaking changes\nRename Foo.'
        self.assertEqual(self.generate()['entries'], [{**entry, 'breaking': 'Rename Foo.'}])
        self.assertIn('## Breaking Changes\n\n- Original approved pending entry in [PR]', self.notes())
        self.assertNotIn('## Fixed', self.notes())
        pulls[0]['body'] = ''
        pulls[0]['labels'] = [{'name': 'Skip-Changelog'}]
        receipt = self.generate()
        self.assertEqual((receipt['entries'], receipt['skipped_prs']), ([], [1]))
        pulls[0]['labels'] = []
        self.git('tag', 'v3.1.0-nightly.20261030')
        self.commit('release bookkeeping')
        self.assertEqual(self.generate()['entries'], [])
        self.assertEqual(self.generate(channel='fortnightly')['entries'], [entry])

    def test_archive_sync_preserves_newer_sections_is_idempotent_and_rejects_conflicts(self):
        path = self.root / MODULE.ARCHIVE
        path.parent.mkdir(parents=True)
        header = 'Header\n\n## [Unreleased]\n\n'
        old = '## v3.0.0 - 2026-10-01\n\n## Fixed\n- Old fix\n'
        new = '## v3.1.0 - 2026-10-31\n\n## Added\n- Fortnightly feature\n\n'
        path.write_text(header + new + old)
        self.git('add', MODULE.ARCHIVE)
        self.git('commit', '-q', '-m', 'fortnightly release')
        self.git('tag', 'v3.1.0')
        concurrent = '## v3.2.0-nightly.20261101 - 2026-11-01\n\n## Fixed\n- Concurrent fix\n\n'
        path.write_text(header + concurrent + old)
        MODULE.sync_archive(self.root, 'v3.1.0')
        expected = path.read_text()
        self.assertIn(new.strip(), expected)
        self.assertIn(concurrent.strip(), expected)
        MODULE.sync_archive(self.root, 'v3.1.0')
        self.assertEqual(path.read_text(), expected)
        path.write_text(expected.replace('Fortnightly feature', 'Conflicting edit'))
        with self.assertRaisesRegex(ValueError, 'differs'):
            MODULE.sync_archive(self.root, 'v3.1.0')
        self.git('tag', 'v3.2.0')
        with self.assertRaisesRegex(ValueError, 'no release changelog section'):
            MODULE.sync_archive(self.root, 'v3.2.0')


if __name__ == '__main__':
    unittest.main()
