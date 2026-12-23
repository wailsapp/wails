#!/usr/bin/env python3
"""Observe the owned imecheck fixture while physical keys exercise the OS IME."""
import argparse
import json
from pathlib import Path
import subprocess
import time


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--state', type=Path, required=True)
    parser.add_argument('--keys', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--capture', type=Path)
    parser.add_argument('--source', default='com.apple.inputmethod.SCIM.ITABC')
    parser.add_argument('--word', default='nihao')
    parser.add_argument('--expected', default='你好')
    parser.add_argument('--convert', action='store_true')
    args = parser.parse_args()
    report = {'input': 'physical CGEvent keycodes through macOS IME', 'states': {}}

    def state():
        return json.loads(args.state.read_text())

    def wait(name, predicate):
        start = time.monotonic()
        while time.monotonic() - start < 5:
            value = state()
            if predicate(value):
                report['states'][name] = value
                return value
            time.sleep(0.05)
        raise AssertionError(f'{name} timeout: {state()}')

    original = state()
    pid = original['PID']

    def key(name):
        subprocess.run([str(args.keys.resolve()), str(pid), name], check=True)

    def capture(name):
        if args.capture:
            subprocess.run([str(args.capture.resolve()), str(pid), str(args.output.with_suffix('')) + '-' + name], check=True)

    try:
        key('select-all')
        wait('selected', lambda value: value['Anchor'] == 0 and value['Caret'] == len(original['Text']))
        wait('inputSourceReady', lambda value: value.get('NativeSource') == args.source)
        key(args.word)
        composing = wait('preedit', lambda value: bool(value['Composition']['Text']))
        assert composing['Text'] == original['Text'], 'preedit mutated committed value'
        capture('preedit')
        key('escape')
        wait('cancelled', lambda value: not value['Composition']['Text'] and value['Text'] == original['Text'])
        key('select-all')
        wait('selectedAgain', lambda value: value['Anchor'] == 0 and value['Caret'] == len(original['Text']))
        key(args.word)
        wait('preeditAgain', lambda value: bool(value['Composition']['Text']))
        key('space')
        if args.convert:
            capture('candidate')
            key('enter')
        wait('committed', lambda value: value['Text'] == args.expected and not value['Composition']['Text'])
        capture('committed')
        key('undo')
        wait('undo', lambda value: value['Text'] == original['Text'])
        report['passed'] = True
    finally:
        args.output.write_text(json.dumps(report, indent=2, ensure_ascii=False) + '\n')


if __name__ == '__main__':
    main()
