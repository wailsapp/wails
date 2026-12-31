#!/usr/bin/env python3
"""Build and run bounded Wails native/webview checks in a Linux, Windows or macOS desktop session."""
import argparse
from pathlib import Path
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent.parent


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--output-dir', type=Path, default=ROOT.parent / 'outputs/wails-host-check')
    parser.add_argument('--skip-drag', action='store_true', help='omit desktop drag acceptance when the console is locked')
    args = parser.parse_args()
    if sys.platform not in ('darwin', 'linux', 'win32'):
        parser.error('the Wails native-content host supports Windows, Linux GTK4 and macOS')
    args.output_dir.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='fluidui-hostcheck-') as temporary:
        binary = Path(temporary) / ('hostcheck.exe' if sys.platform == 'win32' else 'hostcheck')
        subprocess.run(['go', 'build', '-o', str(binary), './cmd/hostcheck'], cwd=ROOT / 'wailsui', check=True)
        for mode in ('native', 'multiwindow', 'quit', 'attach-failure', 'webview'):
            command = [str(binary), '-mode', mode]
            if (sys.platform in ('linux', 'win32') and mode == 'native') or (sys.platform == 'darwin' and mode == 'multiwindow'):
                command.extend(['-capture', str(args.output_dir.resolve() / 'native.png')])
            result = subprocess.run(command, text=True, stdout=subprocess.PIPE,
                                    stderr=subprocess.STDOUT, timeout=20)
            (args.output_dir / (mode + '.log')).write_text(result.stdout)
            marker = f'HOSTCHECK_PASS mode={mode} '
            if result.returncode != 0 or marker not in result.stdout:
                raise RuntimeError(f'{mode} failed; see {args.output_dir / (mode + ".log")}')
            print(next(line for line in result.stdout.splitlines() if marker in line), flush=True)

        if sys.platform in ('darwin', 'win32') and not args.skip_drag:
            subprocess.run(['go', 'build', '-o', str(binary), './cmd/dragcheck'], cwd=ROOT / 'wailsui', check=True)
            result = subprocess.run([str(binary)], text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=20)
            (args.output_dir / 'drag.log').write_text(result.stdout)
            if result.returncode or 'DRAGCHECK_PASS ' not in result.stdout:
                raise RuntimeError(f'native drag failed; see {args.output_dir / "drag.log"}')
            print(next(line for line in result.stdout.splitlines() if 'DRAGCHECK_PASS ' in line), flush=True)


if __name__ == '__main__':
    main()
