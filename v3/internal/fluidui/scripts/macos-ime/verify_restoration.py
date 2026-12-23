#!/usr/bin/env python3
"""Compare private baseline after owned apps exit; print only restoration booleans."""
import argparse
import json
import plistlib
import subprocess
from pathlib import Path

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--helper', type=Path, required=True)
p.add_argument('--baseline', type=Path, required=True)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
before = plistlib.loads(a.baseline.read_bytes())
after = plistlib.loads(subprocess.check_output([str(a.helper), '--private-state']))
result = {
    'selectedRestored': before['selected']['id'] == after['selected']['id'],
    'enabledRestored': {s['id']: s['enabled'] for s in before['sources']} == {s['id']: s['enabled'] for s in after['sources']},
}
for name in ['preferencesAnyHost', 'preferencesCurrentHost']:
    result[name + 'Restored'] = before[name] == after[name]
a.output.write_text(json.dumps(result, indent=2) + '\n')
if not all(result.values()):
    raise SystemExit('Restoration mismatch; retain private recovery journal')
print('Exact input sources and both preference scopes restored after owned app exit')
