#!/usr/bin/env python3
"""Run real Linux IBus input in a private X11 desktop, leaving user settings intact."""
import argparse
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile
import time


SESSION = r'''
gsettings set org.freedesktop.ibus.general use-system-keyboard-layout true
ibus-daemon --xim --address="$IBUS_ADDRESS" --emoji-extension=disable >"$FLUIDUI_IME_OUTPUT/ibus.log" 2>&1 &
audit_ibus_pid=$!
trap 'kill "$audit_ibus_pid" 2>/dev/null || true' EXIT
for audit_attempt in $(seq 1 50); do
    if ibus list-engine >"$FLUIDUI_IME_OUTPUT/engines.txt" 2>/dev/null; then break; fi
    sleep .2
done
node "$1"
'''


def stop(process):
    # Every process group was created by this runner, including the private bus
    # and its activated services. Never kill services by a shared process name.
    try:
        os.killpg(process.pid, signal.SIGTERM)
    except ProcessLookupError:
        return
    try:
        process.wait(timeout=3)
    except subprocess.TimeoutExpired:
        os.killpg(process.pid, signal.SIGKILL)
        process.wait()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--xvfb', default=shutil.which('Xvfb'))
    parser.add_argument('--display', type=int, default=143)
    parser.add_argument('--output', type=Path, default=Path('artifacts/browser-ime-checks'))
    args = parser.parse_args()
    if not args.xvfb or args.display < 1:
        parser.error('provide --xvfb and an unused positive X11 display number')
    for command in ('dbus-run-session', 'ibus-daemon', 'ibus', 'gsettings', 'xdpyinfo', 'xdotool', 'import', 'node'):
        if not shutil.which(command):
            parser.error(f'missing prerequisite: {command}')
    lock = Path(f'/tmp/.X{args.display}-lock')
    if lock.exists() or Path(f'/tmp/.X11-unix/X{args.display}').exists():
        parser.error(f'display {args.display} is already reserved')
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='fluidui-ime-') as directory:
        private = Path(directory)
        for name in ('config', 'cache', 'data', 'runtime'):
            (private / name).mkdir(mode=0o700)
        env = dict(os.environ, DISPLAY=f':{args.display}', GDK_BACKEND='x11',
                   GTK_IM_MODULE='ibus', XMODIFIERS='@im=ibus',
                   IBUS_ADDRESS=f'unix:path={private / "runtime/ibus"}',
                   XDG_CONFIG_HOME=str(private / 'config'), XDG_CACHE_HOME=str(private / 'cache'),
                   XDG_DATA_HOME=str(private / 'data'), XDG_RUNTIME_DIR=str(private / 'runtime'),
                   FLUIDUI_IME_OUTPUT=str(output))
        env.pop('WAYLAND_DISPLAY', None)
        processes = []
        try:
            with (output / 'xvfb.log').open('w') as log:
                server = subprocess.Popen([args.xvfb, env['DISPLAY'], '-screen', '0', '1280x1000x24', '-nolisten', 'tcp'],
                                          env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
            processes.append(server)
            for _ in range(50):
                if server.poll() is not None:
                    raise RuntimeError('private Xvfb exited; see xvfb.log')
                owned = lock.exists() and lock.read_text().strip() == str(server.pid)
                if owned and subprocess.run(['xdpyinfo'], env=env, stdout=subprocess.DEVNULL,
                                            stderr=subprocess.DEVNULL).returncode == 0:
                    break
                time.sleep(.1)
            else:
                raise RuntimeError('private Xvfb did not become ready')
            with (output / 'session.log').open('w') as log:
                session = subprocess.Popen(['dbus-run-session', '--', 'bash', '-eu', '-c', SESSION,
                                            'fluidui-ime', str(Path(__file__).with_suffix('.mjs'))],
                                           env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True)
                processes.append(session)
                result = session.wait(timeout=180)
            if result:
                raise RuntimeError(f'IME check failed with exit {result}; see {output / "session.log"}')
            print(f'Actual IBus check passed: {output / "report.json"}')
        finally:
            for process in reversed(processes):
                stop(process)


if __name__ == '__main__':
    main()
