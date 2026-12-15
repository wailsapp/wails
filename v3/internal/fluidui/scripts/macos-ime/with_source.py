#!/usr/bin/env python3
"""Run an owned foreground IME check with a durable, guarded source transaction."""
import argparse
from contextlib import contextmanager
import datetime
import json
import os
import plistlib
import signal
import sys
from pathlib import Path
import subprocess
import time


@contextmanager
def deferred_cleanup_signals():
    previous = signal.pthread_sigmask(signal.SIG_BLOCK, {signal.SIGINT, signal.SIGTERM})
    try:
        yield
    finally:
        # Deliver pending termination only after restoration and its journal.
        signal.pthread_sigmask(signal.SIG_SETMASK, previous)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--helper', type=Path, required=True)
    parser.add_argument('--pid', type=int, required=True, help='already foreground owned application PID')
    parser.add_argument('--source', default='com.apple.inputmethod.SCIM.ITABC')
    parser.add_argument('--baseline', type=Path, required=True, help='new private restoration plist')
    parser.add_argument('--timeout', type=float, default=60)
    parser.add_argument('command', nargs=argparse.REMAINDER)
    args = parser.parse_args()
    command = args.command[1:] if args.command[:1] == ['--'] else args.command
    if args.pid <= 0 or not 0 < args.timeout <= 120 or not command:
        parser.error('positive owned PID, timeout at most120 seconds and command required')
    helper = str(args.helper.resolve())

    def inventory():
        return plistlib.loads(subprocess.check_output([helper, '--private-state']))

    expected_enabled = {}
    expected_preferences = {}
    expected_layout = None
    selected_layout = None
    scopes = ('preferencesAnyHost', 'preferencesCurrentHost')

    def check(expected, compare_preferences=True):
        state = inventory()
        if state['foregroundPID'] != args.pid or state['selected']['id'] != expected:
            raise RuntimeError('foreground/source changed independently; stop and preserve durable baseline')
        if state.get('keyboardLayoutID') != expected_layout:
            raise RuntimeError('keyboard layout changed independently; preserve recovery baseline')
        if {item['id']: item['enabled'] for item in state['sources']} != expected_enabled:
            raise RuntimeError('enabled sources changed independently; preserve recovery baseline')
        if compare_preferences and any(state[name] != expected_preferences[name] for name in scopes):
            raise RuntimeError('source preferences changed independently; preserve recovery baseline')
        return state

    initial = inventory()
    if initial['foregroundPID'] != args.pid:
        raise RuntimeError('owned test application is not foreground')
    original = initial['selected']['id']
    original_layout = initial.get('keyboardLayoutID')
    if not isinstance(original_layout, str) or not original_layout:
        raise RuntimeError('public keyboard-layout identity unavailable')
    expected_layout = original_layout
    sources = {source['id']: source for source in initial['sources']}
    expected_enabled.update({ident: item['enabled'] for ident, item in sources.items()})
    expected_preferences.update({name: initial[name] for name in scopes})
    source = sources[args.source]
    if not source['selectCapable']:
        raise RuntimeError('requested source is not selectable')
    parent = next((item for item in sources.values() if item.get('bundle') == source.get('bundle')
                   and item.get('type') == 'TISTypeKeyboardInputMethodModeEnabled'), None)
    args.baseline.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run([helper, '--snapshot', str(args.baseline)], check=True, stdout=subprocess.DEVNULL)
    check(original)
    journal_path = args.baseline.with_suffix('.journal.json')
    journal = {'pid': args.pid, 'source': args.source, 'original': original,
               'baseline': str(args.baseline), 'status': 'prepared', 'enableAttempts': [], 'enabledByTest': []}

    def record(status):
        journal['status'] = status
        temporary = journal_path.with_suffix('.tmp')
        fd = os.open(temporary, os.O_WRONLY | os.O_CREAT | os.O_TRUNC, 0o600)
        with os.fdopen(fd, 'w') as output:
            json.dump(journal, output, indent=2)
            output.flush()
            os.fsync(output.fileno())
        temporary.replace(journal_path)

    expected = original
    owned_enabled = []
    child = None
    changed = False
    original_entries = [entry for scope in scopes for entry in initial[scope].get('AppleEnabledInputSources', [])
                        if isinstance(entry, dict) and entry.get('KeyboardLayout Name') == sources[original].get('name')]

    def owned_entry(entry, include_original):
        if isinstance(entry, str):
            return entry in ({args.source, source.get('mode'), source.get('bundle'), original} if include_original
                             else {args.source, source.get('mode'), source.get('bundle')})
        if not isinstance(entry, dict):
            return False
        mode = entry.get('Input Mode', entry.get('InputMode', entry.get('InputModeID')))
        if source.get('bundle') and entry.get('Bundle ID') == source['bundle'] and mode in (None, args.source, source.get('mode')):
            return True
        return include_original and entry in original_entries

    def validate_preference_change(operation, before, after):
        allowed = ({'AppleEnabledInputSources'} if operation != '--select' else
                   {'AppleSelectedInputSources', 'AppleCurrentKeyboardLayoutInputSourceID', 'AppleInputSourceHistory', 'AppleInputSourceUpdateTime'})
        for key in before.keys() | after.keys():
            old, new = before.get(key), after.get(key)
            if old == new:
                continue
            if key not in allowed:
                raise RuntimeError('unowned preference changed during source operation')
            if key == 'AppleCurrentKeyboardLayoutInputSourceID':
                if new != expected_layout or old not in (None, original_layout, selected_layout):
                    raise RuntimeError('unowned keyboard-layout preference changed during source operation')
                continue
            if key == 'AppleInputSourceUpdateTime':
                if not isinstance(new, datetime.datetime) or (old is not None and not isinstance(old, datetime.datetime)):
                    raise RuntimeError('unexpected input-source timestamp shape')
                continue
            if isinstance(old or [], list) and isinstance(new or [], list):
                include_original = operation == '--select'
                if [entry for entry in old or [] if not owned_entry(entry, include_original)] != [entry for entry in new or [] if not owned_entry(entry, include_original)]:
                    raise RuntimeError('unrelated preference entries changed during source operation')
            elif not owned_entry(new, True) or (old is not None and not owned_entry(old, True)):
                raise RuntimeError('unrelated source preference changed during source operation')

    def apply(operation, identifier, selected):
        nonlocal expected, expected_layout, selected_layout
        check(expected)
        subprocess.run([helper, operation, identifier, str(args.pid), expected], check=True)
        expected = selected
        after = inventory()
        if after['foregroundPID'] != args.pid or after['selected']['id'] != expected:
            raise RuntimeError('foreground/source changed independently during source operation')
        enabled = {item['id']: item['enabled'] for item in after['sources']}
        changed_ids = {ident for ident in enabled.keys() | expected_enabled.keys()
                       if enabled.get(ident) != expected_enabled.get(ident)}
        allowed_ids = set(owned_enabled) if operation == '--disable' else {identifier}
        if not changed_ids <= allowed_ids:
            raise RuntimeError('unrelated enabled sources changed during source operation')
        layout = after.get('keyboardLayoutID')
        if operation == '--select' and identifier == args.source and selected_layout is None:
            if not isinstance(layout, str) or not layout:
                raise RuntimeError('selected keyboard-layout identity unavailable')
            # Freeze the public layout identity once for this owned selection.
            # Later guards never learn new aliases from changing process state.
            selected_layout = layout
            expected_layout = layout
            journal['selectedKeyboardLayoutID'] = layout
        elif operation == '--select' and identifier == original:
            expected_layout = original_layout
        if layout != expected_layout:
            raise RuntimeError('keyboard layout changed independently during source operation')
        expected_enabled.update(enabled)
        for scope in scopes:
            validate_preference_change(operation, expected_preferences[scope], after[scope])
        expected_preferences.update({name: after[name] for name in scopes})

    record('prepared')
    try:
        for item in [parent, source]:
            if item and not item['enabled']:
                check(expected)
                changed = True
                journal['enableAttempts'].append(item['id'])
                record('enabling')
                owned_enabled.append(item['id'])
                apply('--enable', item['id'], expected)
                journal['enabledByTest'].append(item['id'])
                record('enabled')
        check(expected)
        changed = True
        record('selecting')
        apply('--select', args.source, args.source)
        expected = args.source
        check(expected)
        record('running')
        child = subprocess.Popen(command, start_new_session=True)
        deadline = time.monotonic() + args.timeout
        while child.poll() is None:
            check(expected)
            if time.monotonic() >= deadline:
                raise TimeoutError('owned IME test timed out')
            time.sleep(0.1)
        if child.returncode:
            raise subprocess.CalledProcessError(child.returncode, command)
    finally:
        with deferred_cleanup_signals():
            try:
                if child and child.poll() is None:
                    try:
                        os.killpg(child.pid, 15)
                    except ProcessLookupError:
                        pass
                    try:
                        child.wait(timeout=3)
                    except subprocess.TimeoutExpired:
                        try:
                            os.killpg(child.pid, 9)
                        except ProcessLookupError:
                            pass
                        child.wait()
            finally:
                if changed:
                    try:
                        check(expected)
                        record('restoring')
                        apply('--select', original, original)
                        expected = original
                        for identifier in reversed(owned_enabled):
                            apply('--disable', identifier, expected)
                        expected_path = args.baseline.with_suffix('.expected.plist')
                        with open(os.open(expected_path, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600), 'wb') as output:
                            plistlib.dump(expected_preferences, output)
                            output.flush()
                            os.fsync(output.fileno())
                        check(expected)
                        subprocess.run([helper, '--restore-preferences', str(args.baseline), str(expected_path), str(args.pid), expected], check=True)
                        expected_preferences.update({name: initial[name] for name in scopes})
                        expected_enabled.update({ident: item['enabled'] for ident, item in sources.items()})
                        check(expected)
                        record('restored')
                    except Exception as error:
                        journal['restorationError'] = str(error)
                        record('restoration-required')
                        raise
                else:
                    record('unchanged')


if __name__ == '__main__':
    # Normal termination must run the source restoration finally block. A hard
    # kill still leaves the exclusive baseline and journal for recovery.
    signal.signal(signal.SIGTERM, lambda number, _frame: sys.exit(128 + number))
    main()
