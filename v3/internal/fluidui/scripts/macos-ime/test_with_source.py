import importlib.util
import json
import plistlib
import signal
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('with_source', Path(__file__).with_name('with_source.py'))
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)


class SourceTransactionTests(unittest.TestCase):
    def exercise(self, interference=None):
        original, mode, parent = 'original', 'pinyin', 'scim'
        state = {'keyboardLayoutID': 'original-layout', 'foregroundPID': 42, 'selected': {'id': original}, 'preferencesAnyHost': {}, 'preferencesCurrentHost': {}, 'sources': [
            {'id': 'unrelated', 'enabled': False, 'selectCapable': True, 'type': 'TISTypeKeyboardInputMode'},
            {'id': original, 'enabled': True, 'selectCapable': True, 'type': 'TISTypeKeyboardLayout'},
            {'id': parent, 'bundle': 'SCIM', 'enabled': False, 'selectCapable': False, 'type': 'TISTypeKeyboardInputMethodModeEnabled'},
            {'id': mode, 'bundle': 'SCIM', 'enabled': False, 'selectCapable': True, 'type': 'TISTypeKeyboardInputMode'},
        ]}
        if interference == 'aliased-mode':
            state['sources'][-1]['mode'] = 'Japanese'
        calls = []

        def run(command, **unused):
            calls.append(command[1:])
            operation = command[1]
            if operation == '--snapshot':
                Path(command[2]).write_text('private baseline')
            if operation == '--select':
                state['selected']['id'] = command[2]
                state['keyboardLayoutID'] = 'pinyin-layout' if command[2] == mode else 'original-layout'
                if interference in ('layout-alias', 'layout-change', 'layout-preference'):
                    state['preferencesAnyHost']['AppleCurrentKeyboardLayoutInputSourceID'] = state['keyboardLayoutID']
            if operation in ('--enable', '--disable'):
                next(item for item in state['sources'] if item['id'] == command[2])['enabled'] = operation == '--enable'
                if interference == 'aliased-mode' and operation == '--enable' and command[2] == parent:
                    state['preferencesAnyHost']['AppleEnabledInputSources'] = [{'Bundle ID': 'SCIM', 'Input Mode': 'Japanese'}]
                if interference == 'persisted-mode' and operation == '--disable' and command[2] == parent:
                    next(item for item in state['sources'] if item['id'] == mode)['enabled'] = True
            if operation == '--disable' and command[2] == mode and interference in ('sigint-cleanup', 'sigterm-cleanup'):
                signal.raise_signal(signal.SIGINT if interference == 'sigint-cleanup' else signal.SIGTERM)
            if operation == '--restore-preferences':
                state['preferencesAnyHost'] = {}
                next(item for item in state['sources'] if item['id'] == mode)['enabled'] = False

        class Child:
            pid = 100
            returncode = None
            polls = 0

            def poll(self):
                self.polls += 1
                if interference == 'child-exit-race' and self.polls == 2:
                    raise RuntimeError('child body failure')
                if interference == 'child-exit-race' and self.polls == 3:
                    return None
                if self.polls == 1:
                    if interference == 'layout-change':
                        state['keyboardLayoutID'] = 'unrelated-layout'
                    if interference == 'layout-preference':
                        state['preferencesAnyHost']['AppleCurrentKeyboardLayoutInputSourceID'] = 'unrelated-layout'
                    if interference == 'focus':
                        state['foregroundPID'] = 99
                    if interference == 'source':
                        state['selected']['id'] = 'user-choice'
                    if interference == 'enabled':
                        state['sources'][0]['enabled'] = True
                    if interference == 'preferences':
                        state['preferencesCurrentHost']['AppleInputSourceHistory'] = ['user-choice']
                    return None
                self.returncode = 0
                return 0

            def wait(self, timeout=None):
                self.returncode = 0
                return 0

        with tempfile.TemporaryDirectory() as directory:
            baseline = Path(directory) / 'baseline.plist'
            args = ['with_source.py', '--helper', '/owned/helper', '--pid', '42', '--source', mode,
                    '--baseline', str(baseline), '--', '/owned/check']
            with patch.object(runner.subprocess, 'check_output', side_effect=lambda *args, **kwargs: plistlib.dumps(state)), \
                 patch.object(runner.subprocess, 'run', side_effect=run), \
                 patch.object(runner.subprocess, 'Popen', return_value=Child()), \
                 patch.object(runner.time, 'sleep'), patch.object(runner.os, 'killpg', side_effect=ProcessLookupError), patch('sys.argv', args):
                if interference == 'child-exit-race':
                    with self.assertRaisesRegex(RuntimeError, 'child body failure'):
                        runner.main()
                elif interference in ('sigint-cleanup', 'sigterm-cleanup'):
                    with self.assertRaises(KeyboardInterrupt if interference == 'sigint-cleanup' else SystemExit):
                        runner.main()
                elif interference and interference not in ('persisted-mode', 'aliased-mode', 'layout-alias'):
                    with self.assertRaisesRegex(RuntimeError, 'changed independently'):
                        runner.main()
                else:
                    runner.main()
            journal = json.loads(baseline.with_suffix('.journal.json').read_text())
        return state, calls, journal

    def test_keyboard_layout_alias_is_frozen_from_public_identity(self):
        state, _, journal = self.exercise('layout-alias')
        self.assertEqual(journal['selectedKeyboardLayoutID'], 'pinyin-layout')
        self.assertEqual(journal['status'], 'restored')
        self.assertEqual(state['keyboardLayoutID'], 'original-layout')
        self.assertEqual(state['preferencesAnyHost'], {})

    def test_later_keyboard_layout_change_is_not_learned_or_restored_over(self):
        state, calls, journal = self.exercise('layout-change')
        self.assertEqual(state['keyboardLayoutID'], 'unrelated-layout')
        self.assertEqual(journal['status'], 'restoration-required')
        self.assertFalse(any(call[0] in ('--disable', '--restore-preferences') for call in calls))

    def test_unrelated_layout_preference_is_not_accepted_as_frozen_alias(self):
        state, calls, journal = self.exercise('layout-preference')
        self.assertEqual(state['preferencesAnyHost']['AppleCurrentKeyboardLayoutInputSourceID'], 'unrelated-layout')
        self.assertEqual(journal['status'], 'restoration-required')
        self.assertFalse(any(call[0] in ('--disable', '--restore-preferences') for call in calls))

    def test_source_mode_alias_is_owned_only_from_sdk_property(self):
        state, _, journal = self.exercise('aliased-mode')
        self.assertEqual(journal['status'], 'restored')
        self.assertEqual(state['preferencesAnyHost'], {})

    def test_restores_selection_modes_parent_and_preferences(self):
        state, calls, journal = self.exercise()
        self.assertEqual(journal['status'], 'restored')
        self.assertEqual(state['selected']['id'], 'original')
        self.assertEqual([item['id'] for item in state['sources'] if item['enabled']], ['original'])
        self.assertEqual([call[1] for call in calls if call[0] == '--disable'], ['pinyin', 'scim'])
        self.assertEqual(calls[-1][0], '--restore-preferences')

    def test_foreground_change_preserves_user_state_and_recovery_baseline(self):
        state, calls, journal = self.exercise('focus')
        self.assertEqual(state['foregroundPID'], 99)
        self.assertEqual(journal['status'], 'restoration-required')
        self.assertFalse(any(call[0] in ('--disable', '--restore-preferences') for call in calls))
        self.assertEqual([call[1] for call in calls if call[0] == '--select'], ['pinyin'])

    def test_user_source_change_is_not_overwritten(self):
        state, calls, journal = self.exercise('source')
        self.assertEqual(state['selected']['id'], 'user-choice')
        self.assertEqual(journal['status'], 'restoration-required')
        self.assertFalse(any(call[0] in ('--disable', '--restore-preferences') for call in calls))

    def test_child_exit_between_poll_and_kill_cannot_skip_restoration(self):
        _, _, journal = self.exercise('child-exit-race')
        self.assertEqual(journal['status'], 'restored')

    def test_interrupt_during_cleanup_waits_until_journal_is_restored(self):
        _, _, journal = self.exercise('sigint-cleanup')
        self.assertEqual(journal['status'], 'restored')

    def test_termination_during_cleanup_waits_until_journal_is_restored(self):
        def terminate(_number, _frame):
            raise SystemExit(143)
        previous = signal.signal(signal.SIGTERM, terminate)
        try:
            _, _, journal = self.exercise('sigterm-cleanup')
            self.assertEqual(journal['status'], 'restored')
        finally:
            signal.signal(signal.SIGTERM, previous)

    def test_owned_mode_persistence_is_verified_after_preference_restoration(self):
        state, calls, journal = self.exercise('persisted-mode')
        self.assertEqual(journal['status'], 'restored')
        self.assertEqual([item['id'] for item in state['sources'] if item['enabled']], ['original'])

    def test_unrelated_enablement_is_not_disabled_by_cleanup(self):
        state, calls, journal = self.exercise('enabled')
        self.assertTrue(state['sources'][0]['enabled'])
        self.assertEqual(journal['status'], 'restoration-required')
        self.assertFalse(any(call[0] in ('--disable', '--restore-preferences') for call in calls))

    def test_independent_known_preference_edit_is_preserved(self):
        state, calls, journal = self.exercise('preferences')
        self.assertEqual(state['preferencesCurrentHost']['AppleInputSourceHistory'], ['user-choice'])
        self.assertEqual(journal['status'], 'restoration-required')
        self.assertFalse(any(call[0] in ('--disable', '--restore-preferences') for call in calls))


if __name__ == '__main__':
    unittest.main()
