#!/usr/bin/env python3
"""Record the flex demo's fixed heading while moving and resizing its X11 window.

Requires a running, dark, 1x GPU flex gallery started with --diagnostics,
xdotool and ffmpeg. This deliberately moves the specified window; its original
geometry is restored afterwards. GPU diagnostics must belong to that process.
"""
import argparse
from collections import Counter
import json
import os
from pathlib import Path
import random
import subprocess
import sys
import time


def command(*args):
    return subprocess.check_output(args, text=True)


def gpu_evidence(path, pid):
    report = json.loads(Path(path).read_text())
    device = report.get('device', {})
    if report.get('process_id') != pid:
        raise RuntimeError('GPU diagnostics do not belong to the selected window process')
    if (report.get('initialized') is not True or device.get('verified') is not True or
            device.get('graphics_library') != 'OpenGL' or device.get('api') != 'OpenGL' or
            not device.get('device') or device.get('software') is not False or
            device.get('test_only_software') is not False or
            report.get('rendered_frames', 0) <= 0 or report.get('backend_draw_submissions', 0) <= 0):
        raise RuntimeError('The selected gallery has no verified hardware GPU rendering evidence')
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--window-id', required=True)
    parser.add_argument('--gpu-diagnostics', required=True,
                        help='live gallery --diagnostics JSON for the selected window')
    parser.add_argument('--output', default='artifacts/resize-check.mkv')
    args = parser.parse_args()
    if sys.platform != 'linux':
        parser.error('this X11 capture check requires Linux; it cannot capture macOS windows')
    window = args.window_id
    pid = int(command('xdotool', 'getwindowpid', window).strip())
    gpu = gpu_evidence(args.gpu_diagnostics, pid)
    geometry = dict(line.split('=', 1) for line in command('xdotool', 'getwindowgeometry', '--shell', window).splitlines())
    output = Path(args.output)
    output.parent.mkdir(parents=True, exist_ok=True)
    recorder = subprocess.Popen([
        'ffmpeg', '-y', '-loglevel', 'error', '-f', 'x11grab',
        '-video_size', '256x80', '-framerate', '60', '-window_id', window,
        '-i', os.environ.get('DISPLAY', ':0'), '-t', '5', '-c:v', 'ffv1', str(output),
    ])
    try:
        time.sleep(.3)
        rng = random.Random(20261004)
        for i in range(40):
            height = 636 if i < 20 else rng.randint(450, 950)
            command('xdotool', 'windowsize', window, str(rng.randint(560, 1100)), str(height))
            if i % 4 == 0:
                command('xdotool', 'windowmove', window, str(rng.randint(1800, 2400)), str(rng.randint(100, 350)))
            time.sleep(.07)
    finally:
        command('xdotool', 'windowsize', window, geometry['WIDTH'], geometry['HEIGHT'])
        command('xdotool', 'windowmove', window, geometry['X'], geometry['Y'])
        recorder.wait(timeout=15)
    if recorder.returncode != 0:
        raise RuntimeError('window capture failed')
    pixels = subprocess.check_output([
        'ffmpeg', '-loglevel', 'error', '-i', str(output),
        '-vf', 'crop=210:32:24:24', '-f', 'rawvideo', '-pix_fmt', 'rgb24', '-',
    ])
    size = 210 * 32 * 3
    counts = Counter(pixels[i:i + size] for i in range(0, len(pixels), size))
    if not counts or len(pixels) % size:
        raise RuntimeError('incomplete frame capture')
    # The heading does not wrap within these widths; every captured frame must
    # contain the same pixels at the same client coordinates, including during
    # resizing. A partial/blank/displaced heading fails this check.
    report = {
        'scope': 'X11 drawable movement/resize capture of a process with verified hardware GPU rendering',
        'process_id': pid,
        'gpu': gpu,
        'frames': len(pixels) // size,
        'unique_heading_crops': len(counts),
        'frame_groups': [n for _, n in counts.most_common()],
        'passed': len(counts) == 1 and len(pixels) // size >= 250,
    }
    output.with_suffix('.json').write_text(json.dumps(report, indent=2) + '\n')
    print(json.dumps(report))
    return 0 if report['passed'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
