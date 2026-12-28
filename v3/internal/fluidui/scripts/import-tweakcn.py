#!/usr/bin/env python3
"""Refresh the tweakcn registry snapshot; normal builds use the saved JSON.

Reads preset names/labels from a pinned upstream catalog without executing it.
Registry responses are saved with their fetch time; regenerate native Go values
with generate-themes.py afterwards. No fonts, packages or CSS are installed.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timezone
import json
from pathlib import Path
import re
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parent.parent
CATALOG_COMMIT = 'a3b47b37cba97dd637de517aab52c45ec0f83456'
REGISTRY = 'https://tweakcn.com/r/themes/{name}.json'


def catalog_entries(source):
    pattern = r'^  (?:"([a-z0-9-]+)"|([a-z0-9-]+)): \{\s*label: "([^"\n]+)"'
    entries = [(quoted or bare, label) for quoted, bare, label in re.findall(pattern, source, re.M)]
    if not entries or len({name for name, _ in entries}) != len(entries):
        raise ValueError('Upstream preset catalog is empty or has duplicate names')
    return entries


def fetch_preset(entry):
    name, label = entry
    with urlopen(REGISTRY.format(name=name), timeout=30) as response:
        item = json.load(response)
    if item.get('name') != name or item.get('type') != 'registry:style':
        raise ValueError(f'Unexpected registry item for {name}')
    for mode in ('light', 'dark'):
        if not item.get('cssVars', {}).get(mode):
            raise ValueError(f'Missing {mode} palette for {name}')
    return {**item, 'label': label}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--commit', default=CATALOG_COMMIT, help='upstream catalog commit (40 hex digits)')
    args = parser.parse_args()
    if not re.fullmatch(r'[a-f0-9]{40}', args.commit):
        parser.error('--commit must be a full Git commit hash')
    path = 'utils/theme-presets.ts'
    with urlopen(f'https://raw.githubusercontent.com/jnsahaj/tweakcn/{args.commit}/{path}', timeout=30) as response:
        entries = catalog_entries(response.read().decode())
    with ThreadPoolExecutor(max_workers=4) as pool:
        themes = list(pool.map(fetch_preset, entries))
    snapshot = {
        'source': REGISTRY,
        'catalogSource': f'https://github.com/jnsahaj/tweakcn/blob/{args.commit}/{path}',
        'fetchedAt': datetime.now(timezone.utc).isoformat(),
        'license': 'Apache-2.0',
        'themes': themes,
    }
    destination = ROOT/'reference/upstream/tweakcn-presets.json'
    destination.write_text(json.dumps(snapshot, indent=2)+'\n')
    print(f'Saved {len(themes)} light/dark presets to {destination}')


if __name__ == '__main__':
    main()
