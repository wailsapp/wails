#!/usr/bin/env python3
"""Check physical shortcuts and visible Edit menu actions in an owned fixture."""
import argparse
import json
from pathlib import Path
import subprocess
import time

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--state', type=Path, required=True)
p.add_argument('--keys', type=Path, required=True)
p.add_argument('--menu', type=Path, required=True)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
report = {'states': {}}
state = lambda: json.loads(a.state.read_text())
pid = state()['PID']

def wait(name, predicate):
    end = time.monotonic() + 5
    while time.monotonic() < end:
        value = state()
        if predicate(value):
            report['states'][name] = value
            return
        time.sleep(.05)
    raise AssertionError(f'{name}: {state()}')

def key(action):
    subprocess.run([str(a.keys), str(pid), action], check=True)

def menu(action):
    subprocess.run([str(a.menu), str(pid), action], check=True)

try:
    key('select-all')
    wait('physicalSelectAll', lambda s: s['Anchor'] == 0 and s['Caret'] == 6)
    key('letter-n')
    wait('physicalReplacement', lambda s: s['Text'] == 'n')
    key('undo')
    wait('physicalUndo', lambda s: s['Text'] == 'FluidUI')
    menu('Redo')
    wait('menuRedo', lambda s: s['Text'] == 'n')
    menu('Select All')
    wait('menuSelectAll', lambda s: s['Anchor'] == 0 and s['Caret'] == 1)
    menu('Undo')
    wait('menuUndo', lambda s: s['Text'] == 'FluidUI')
    report['passed'] = True
finally:
    a.output.write_text(json.dumps(report, indent=2) + '\n')
