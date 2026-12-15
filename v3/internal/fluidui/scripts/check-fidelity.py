#!/usr/bin/env python3
"""Historical CPU raster comparison; this does not validate GPU application output."""
import argparse
import hashlib
from itertools import product
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent.parent
VIEWS = ('controls', 'groups', 'selection', 'scroll', 'variety', 'overlays', 'dialog', 'menus', 'content', 'media', 'calendar', 'command', 'sheet', 'alertdialog', 'structure', 'otp', 'inputgroup', 'hovercard', 'buttongroup', 'combobox', 'contextmenu')


def run(*args, cwd=ROOT, **kwargs):
    return subprocess.run(args, cwd=cwd, env={**os.environ, 'CGO_ENABLED': '0'}, **kwargs)


def read_metadata(path):
    return json.loads(path.read_text()) if path.exists() else None


def write_environment(summary, args, viewport_suffix):
    environments = {str(density): read_metadata(ROOT / f'artifacts/browser-environment{viewport_suffix}{suffix}.json')
                    for density, suffix in ((1, ''), (2, '@2x'))}
    metadata = {'scope': 'historical CPU raster comparison; not GPU validation',
                'renderer': 'reference/cpu/render (Skia CPU raster)',
                'platform': sys.platform, 'architecture': platform.machine(), 'profile': args.profile,
                'pixel_tolerance': 0 if args.exact else .01, 'browser_environments': environments,
                'font_sha256': hashlib.sha256((ROOT / 'assets/Inter.ttf').read_bytes()).hexdigest(),
                'skia_build': read_metadata(ROOT / 'native/skia/chromium/build.json')}
    (ROOT / 'artifacts' / summary.replace('summary', 'environment', 1)).write_text(json.dumps(metadata, indent=2) + '\n')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--capture', action='store_true', help='rebuild and capture the pinned browser reference first')
    parser.add_argument('--exact', action='store_true', help='require zero differing pixels instead of the interim 1%% gate')
    parser.add_argument('--view', choices=VIEWS, help='verify one reference scene')
    parser.add_argument('--width', type=int, default=772, help='logical viewport width')
    parser.add_argument('--height', type=int, default=636, help='logical viewport height')
    parser.add_argument('--profile', choices=('chromium-linux', 'chromium-macos', 'chromium-windows'),
                        default={'darwin': 'chromium-macos', 'win32': 'chromium-windows'}.get(sys.platform, 'chromium-linux'),
                        help='native raster profile (defaults to the host browser platform)')
    args = parser.parse_args()
    if not 1 <= args.width <= 4096 or not 1 <= args.height <= 4096:
        parser.error('viewport dimensions must be between 1 and 4096')
    viewport_suffix = '' if (args.width, args.height) == (772, 636) else f'-{args.width}x{args.height}'
    views = (args.view,) if args.view else VIEWS
    if args.capture:
        run('node', 'build.mjs', cwd=ROOT / 'reference', check=True)
        for density in (1, 2):
            subprocess.run(['node', 'capture.mjs'], cwd=ROOT / 'reference', env={**os.environ, 'DPR': str(density), 'VIEWS': ','.join(views), 'WIDTH': str(args.width), 'HEIGHT': str(args.height)}, check=True)
    results = []
    failed = False
    with tempfile.TemporaryDirectory(prefix='australis-fidelity-') as temporary:
        suffix = '.exe' if os.name == 'nt' else ''
        render, compare = (str(Path(temporary) / (name + suffix)) for name in ('render', 'compare'))
        run('go', 'build', '-buildvcs=false', '-o', render, './reference/cpu/render', check=True)
        run('go', 'build', '-buildvcs=false', '-o', compare, './cmd/compare', check=True)
        for density, view, theme in product((1, 2), views, ('light', 'dark')):
            suffix = ('' if view == 'controls' else '-' + view) + viewport_suffix + '-' + theme + ('' if density == 1 else '@2x')
            actual = 'artifacts/go' + suffix + '.png'
            expected = 'artifacts/browser' + suffix + '.png'
            report = 'artifacts/fidelity' + suffix + '.json'
            run(render, '-profile', args.profile, '-view', view, '-scale', str(density), '-width', str(args.width), '-height', str(args.height), '-png', actual, *(['-dark'] if theme == 'dark' else []), check=True)
            result = run(compare, '-view', view, '-logical-width', str(args.width), '-logical-height', str(args.height), '-actual', actual, '-expected', expected, '-report', report, '-tolerance', '0' if args.exact else '.01')
            failed |= result.returncode != 0
            results.append({'view': view, 'theme': theme, 'density': density, 'width': args.width, 'height': args.height, 'profile': args.profile, **json.loads((ROOT / report).read_text())[0]})
    summary = 'fidelity-summary' + ('-' + args.view if args.view else '') + viewport_suffix + '.json'
    (ROOT / 'artifacts' / summary).write_text(json.dumps(results, indent=2) + '\n')
    write_environment(summary, args, viewport_suffix)
    return int(failed)


if __name__ == '__main__':
    raise SystemExit(main())
