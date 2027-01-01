"""Exercise release CI decisions using the scripts shipped in the workflows."""
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile
import unittest

import yaml

ROOT = Path(__file__).resolve().parents[2]
WORKFLOWS = ROOT / '.github/workflows'


def workflow(name):
    return yaml.safe_load((WORKFLOWS / f'{name}.yml').read_text())


def step(job, name):
    return next(s for s in job['steps'] if s.get('name') == name)


class ReleaseCI(unittest.TestCase):
    def setUp(self):
        self.build = workflow('build-and-test-v3')['jobs']
        self.release = workflow('nightly-release-v3')['jobs']

    def test_ci_scope(self):
        script = step(self.build['changes'], 'Choose CI scope')['with']['script']
        harness = '''
const assert = require('node:assert/strict');
const context = {eventName: process.env.TEST_EVENT, actor: 'maintainer-rerunning-ci',
  repo: {owner: 'wailsapp', repo: 'wails'},
  payload: {repository: {default_branch: 'master'},
    pull_request: {user: {login: 'pr-author'}, base: {ref: process.env.TEST_BASE}}}};
const core = {setOutput: (k, v) => console.log(JSON.stringify(v)), warning: () => {}, info: () => {}};
const github = {rest: {repos: {getCollaboratorPermissionLevel: async (args) => {
  assert.equal(context.eventName, 'pull_request');
  assert.equal(args.username, 'pr-author');
  if (process.env.TEST_PERMISSION === 'error') throw new Error('API unavailable');
  return {data: {permission: process.env.TEST_PERMISSION}};
}}}};
'''
        # (event, PR base branch, author permission, requested full input, expected full)
        cases = [('pull_request', 'master', permission, '', permission not in ['admin', 'maintain', 'write'])
                 for permission in ['admin', 'maintain', 'write', 'read', 'triage', 'none', 'error']]
        cases += [
            ('pull_request', 'releases/3.1', 'write', '', True),
            ('merge_group', '', 'write', '', True),
            ('workflow_dispatch', '', '', 'true', True),
            ('workflow_dispatch', '', '', 'false', False),
            ('workflow_call', '', '', 'true', True),
            ('workflow_call', '', '', 'false', False),
            ('workflow_call', '', '', '', True),
        ]
        for event, base, permission, request_full, expected in cases:
            with self.subTest(event=event, base=base, permission=permission, request_full=request_full):
                result = subprocess.run(['node', '-e', harness + '(async () => {\n' + script + '\n})()'],
                                        env={**os.environ, 'TEST_EVENT': event, 'TEST_BASE': base, 'TEST_PERMISSION': permission,
                                             'REQUEST_FULL': request_full},
                                        capture_output=True, text=True, check=True)
                self.assertEqual(json.loads(result.stdout), expected)

    def test_merge_group_diff_uses_group_base(self):
        script = step(self.build['changes'], 'Check for changes under v3/')['run']
        for path, expected in [('v3/main.go', 'v3=true'), ('docs/readme.md', 'v3=false')]:
            with self.subTest(path=path), tempfile.TemporaryDirectory() as directory:
                def git(*args):
                    return subprocess.run(['git', '-c', 'user.name=t', '-c', 'user.email=t@t', *args],
                                          cwd=directory, check=True, capture_output=True, text=True).stdout.strip()
                git('init', '-q')
                git('commit', '-q', '--allow-empty', '-m', 'base')
                base = git('rev-parse', 'HEAD')
                changed = Path(directory) / path
                changed.parent.mkdir(parents=True, exist_ok=True)
                changed.write_text('x')
                git('add', '.')
                git('commit', '-q', '-m', 'queued change')
                # A later PR in the same group: HEAD^1 alone would miss the change above.
                git('commit', '-q', '--allow-empty', '-m', 'second queued PR')
                git('remote', 'add', 'origin', directory)
                output = Path(directory) / '.git' / 'output'
                result = subprocess.run(['bash', '-e', '-c', script], cwd=directory,
                                        env={**os.environ, 'EVENT_NAME': 'merge_group', 'MERGE_GROUP_BASE': base,
                                             'GITHUB_OUTPUT': str(output)},
                                        capture_output=True, text=True)
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(output.read_text().strip(), expected)

    def test_release_runs_do_not_use_pr_path_filters(self):
        scripts = [
            (step(self.build['changes'], 'Check for changes under v3/')['run'], 'v3=true'),
            (step(workflow('verify-runtime-assets')['jobs']['verify'],
                  'Detect runtime asset or source changes')['run'], 'relevant=true'),
        ]
        for script, expected in scripts:
            for event in ['schedule', 'workflow_dispatch']:
                with self.subTest(expected=expected, event=event), tempfile.TemporaryDirectory() as directory:
                    output = Path(directory) / 'output'
                    result = subprocess.run(['bash', '-e', '-c', script], cwd=directory,
                                            env={**os.environ, 'EVENT_NAME': event, 'GITHUB_OUTPUT': str(output)},
                                            capture_output=True)
                    self.assertEqual(result.returncode, 0)
                    self.assertEqual(output.read_text().strip(), expected)

    def test_pr_branches_are_allowed_only_for_dry_runs(self):
        script = step(self.release['cadence'], 'Resolve cadence and branch')['run']
        for dry_run, ref, version, allowed in [
            ('true', 'codex/nightly-ci-gate', '', True),
            ('false', 'codex/nightly-ci-gate', '', False),
            ('false', 'master', '', True),
            ('false', 'releases/3.1', '', False),
            ('false', 'releases/3.1', 'v3.1.1', True),
        ]:
            with self.subTest(dry_run=dry_run, ref=ref, version=version), tempfile.TemporaryDirectory() as directory:
                output = Path(directory) / 'output'
                result = subprocess.run(['bash', '-e', '-c', script],
                                        env={**os.environ, 'EVENT_SCHEDULE': '', 'INPUT_CHANNEL': 'nightly',
                                             'INPUT_REF': ref, 'INPUT_VERSION': version, 'INPUT_DRY_RUN': dry_run,
                                             'GITHUB_OUTPUT': str(output)}, capture_output=True)
                self.assertEqual(result.returncode == 0, allowed)

    def test_results_reject_failed_cancelled_and_skipped_full_checks(self):
        script = self.build['build_results']['steps'][0]['run']
        checks = ['test_go', 'test_wasm', 'test_fluidui', 'test_js', 'test_templates', 'test_mac_private_apis', 'cross-compile', 'gtk3-menus', 'msix']
        values = {'needs.changes.result': 'success', 'needs.changes.outputs.v3': 'true',
                  'needs.changes.outputs.full': 'true', **{f'needs.{job}.result': 'success' for job in checks}}

        def run(overrides):
            context = {**values, **overrides}
            rendered = re.sub(r'\$\{\{\s*(.*?)\s*\}\}', lambda m: context[m[1]], script)
            return subprocess.run(['bash', '-e', '-c', rendered], capture_output=True).returncode

        self.assertEqual(run({}), 0)
        for job in ['changes', *checks]:
            for status in ['failure', 'cancelled', 'skipped']:
                with self.subTest(job=job, status=status):
                    self.assertNotEqual(run({f'needs.{job}.result': status}), 0)
        quick = {'needs.changes.outputs.full': 'false',
                 **{f'needs.{job}.result': 'skipped' for job in checks[4:]}}
        self.assertEqual(run(quick), 0)
        self.assertNotEqual(run({**quick, 'needs.test_go.result': 'skipped'}), 0)

    def test_all_release_checks_share_one_snapshot(self):
        snapshot = '${{ needs.cadence.outputs.sha }}'
        self.assertEqual(set(self.release['nightly-release']['needs']),
                         {'cadence', 'full-ci', 'runtime-assets', 'changelog-tests', 'security-scan'})
        self.assertTrue(self.release['full-ci']['with']['full'])
        for job in ['full-ci', 'runtime-assets', 'changelog-tests', 'security-scan']:
            self.assertEqual(self.release[job]['with']['ref'], snapshot)
        checkout = step(self.release['nightly-release'], 'Checkout code')
        self.assertEqual(checkout['with']['ref'], snapshot)
        for name in ['build-and-test-v3', 'cross-compile-test-v3', 'gtk3-menu-test-v3',
                     'msix-smoke-v3', 'verify-runtime-assets', 'changelog-publication-tests', 'semgrep']:
            for job in workflow(name)['jobs'].values():
                for item in job.get('steps', []):
                    if item.get('uses', '').startswith('actions/checkout@'):
                        self.assertEqual(item['with']['ref'], '${{ inputs.ref || github.sha }}', name)
        for job in ['cross-compile', 'gtk3-menus', 'msix']:
            self.assertIn(job, self.build['build_results']['needs'])
            self.assertEqual(self.build[job]['with']['ref'], '${{ inputs.ref || github.sha }}')

    def test_required_checks_run_in_the_merge_queue(self):
        # Each workflow posts a check that master requires. Without the
        # merge_group trigger the queue waits for it until it times out.
        for name in ['build-and-test-v3', 'pr-master', 'semgrep', 'verify-runtime-assets']:
            with self.subTest(workflow=name):
                triggers = workflow(name)[True]
                self.assertIn('merge_group', triggers)

    def test_release_generates_notes_before_checking_or_publishing(self):
        job = self.release['nightly-release']
        steps = job['steps']
        generate = step(job, 'Generate changelog from merged PRs in the tested snapshot')
        self.assertEqual(generate['env']['TESTED_SHA'], '${{ needs.cadence.outputs.sha }}')
        self.assertIn('--target "$TESTED_SHA"', generate['run'])
        self.assertIn('--version "$RELEASE_VERSION"', generate['run'])
        self.assertLess(steps.index(generate), steps.index(step(job, 'Check for unreleased changelog content')))
        self.assertLess(steps.index(generate), steps.index(step(job, 'Run release script')))
        self.assertNotIn('continue-on-error', generate)
        sync = (ROOT / '.github/scripts/sync-release-to-master.sh').read_text()
        self.assertIn('generate-release-changelog.py sync --tag "$tag"', sync)
        self.assertFalse((WORKFLOWS / 'auto-changelog-v3.yml').exists())
        self.assertFalse((WORKFLOWS / 'drop-unreleased-changelog.yml').exists())
        self.assertFalse((ROOT / 'v3/UNRELEASED_CHANGELOG.md').exists())

    def test_retired_staging_file_is_rejected_by_read_only_check(self):
        job = workflow('changelog-publication-tests')['jobs']['publication']
        script = step(job, 'Reject the retired shared changelog file')['run']
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            subprocess.run(['git', 'init', '-q', directory], check=True)
            clean = subprocess.run(['bash', '-e', '-c', script], cwd=directory, capture_output=True)
            self.assertEqual(clean.returncode, 0)
            (root / 'v3').mkdir()
            (root / 'v3/UNRELEASED_CHANGELOG.md').write_text('recreated')
            subprocess.run(['git', '-C', directory, 'add', '.'], check=True)
            rejected = subprocess.run(['bash', '-e', '-c', script], cwd=directory, capture_output=True)
            self.assertNotEqual(rejected.returncode, 0)
            self.assertIn(b'DO NOT recreate', rejected.stdout)

    def test_releases_push_only_a_tag_cut_from_the_tested_commit(self):
        # Branch rules reject direct pushes to master and releases/**.
        job = self.release['nightly-release']
        script = step(job, 'Run release script')['run']
        for channel, ref in [('nightly', 'master'), ('fortnightly', 'master'), ('nightly', 'releases/3.1')]:
            with self.subTest(channel=channel, ref=ref), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                (root / 'v3/tasks/release').mkdir(parents=True)
                fake = root / 'go'
                fake.write_text('#!/bin/sh\necho "$@"\n')
                fake.chmod(0o755)
                result = subprocess.run(['bash', '-e', '-c', script], cwd=directory, check=True,
                                        env={**os.environ, 'PATH': f'{directory}:{os.environ["PATH"]}',
                                             'CHANNEL': channel, 'RELEASE_REF': ref, 'TESTED_SHA': 'abc123',
                                             'DRY_RUN': 'false', 'RELEASE_VERSION': ''},
                                        capture_output=True, text=True)
                args = result.stdout.split()
                self.assertIn('--tag-only', args)
                self.assertEqual(args[args.index('--target') + 1], 'abc123')
        for item in job['steps']:
            self.assertNotIn('git push', item.get('run', ''), item.get('name'))

    def test_every_live_release_is_synced_through_a_pull_request(self):
        sync = step(self.release['nightly-release'], 'Sync release back to master')
        self.assertNotIn('CHANNEL', sync['if'])
        self.assertIn('inputs.dry_run != true', sync['if'])
        # github.token must not stand in: CI on its pull requests needs approval.
        self.assertEqual(sync['env']['GH_TOKEN'], '${{ steps.app.outputs.token || secrets.WAILS_REPO_TOKEN }}')

    def test_release_signs_in_as_the_app_without_a_stored_key(self):
        job = self.release['nightly-release']
        app = step(job, 'Sign in as the release app')
        self.assertEqual(job['steps'][0], app)
        self.assertEqual(job['permissions']['id-token'], 'write')
        self.assertRegex(app['uses'], r'^actions/create-github-app-token@[0-9a-f]{40}$')
        self.assertNotIn('private-key', app['with'])
        # Without permission-* inputs the token gets everything the app has.
        self.assertEqual({k: v for k, v in app['with'].items() if k.startswith('permission-')},
                         {'permission-contents': 'write', 'permission-pull-requests': 'write',
                          'permission-merge-queues': 'write'})
        # A live release falls back to WAILS_REPO_TOKEN; a dry run reports the failure.
        self.assertEqual(app['continue-on-error'], '${{ inputs.dry_run != true }}')
        fallback = 'steps.app.outputs.token || secrets.WAILS_REPO_TOKEN'
        self.assertIn(fallback, step(job, 'Checkout code')['with']['token'])
        self.assertIn(fallback, step(job, 'Setup Git')['run'])
        self.assertIn(fallback, step(job, 'Run release script')['env']['WAILS_REPO_TOKEN'])


if __name__ == '__main__':
    unittest.main()
