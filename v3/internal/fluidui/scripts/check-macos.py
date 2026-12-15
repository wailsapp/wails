#!/usr/bin/env python3
"""Validate GPU applications and bounded shader regressions on a logged-in macOS desktop.

Requires Go and the prepared Ebitengine source, with no Cairo/Pango/Skia setup.
Unit tests, native presentation tests, and verified Metal runs are counted
separately. Historical CPU/browser comparisons are not GPU validation.
"""
import json
from itertools import product
import os
from pathlib import Path
import platform
import subprocess
import sys

ROOT = Path(__file__).resolve().parent.parent
ARTIFACTS = ROOT / 'artifacts/macos'
VIEWS = ('flex', 'controls', 'groups', 'selection', 'scroll', 'variety', 'overlays',
         'dialog', 'menus', 'content', 'media', 'calendar', 'command', 'sheet',
         'alertdialog', 'structure', 'otp', 'inputgroup', 'hovercard', 'buttongroup',
         'combobox', 'contextmenu')


def run(name, command, env, timeout=60):
    print(f'{name}: {" ".join(map(str, command))}', flush=True)
    with (ARTIFACTS / f'{name}.log').open('w') as log:
        subprocess.run(command, cwd=ROOT, env=env, stdout=log,
                       stderr=subprocess.STDOUT, check=True, timeout=timeout)


def check_gpu_report(path, exercise=False):
    report = json.loads(path.read_text())
    gpu = report.get('gpu', report)
    device = gpu.get('device', {})
    if (device.get('verified') is not True or not device.get('device') or
            device.get('graphics_library') != 'Metal' or device.get('api') != 'Metal' or
            device.get('software') is not False or device.get('test_only_software') is not False):
        raise RuntimeError(f'{path}: no verified initialized Metal hardware device')
    if gpu.get('initialized') is not True:
        raise RuntimeError(f'{path}: GPU renderer was not initialized')
    submissions = gpu.get('backend_draw_submissions', 0)
    submissions += sum(frame.get('backend_draw_submissions', 0) for frame in gpu.get('frames', []))
    if submissions <= 0:
        raise RuntimeError(f'{path}: no drawing was submitted to the GPU backend')
    if exercise and len(report.get('completed_exercise_steps', [])) != 5:
        raise RuntimeError(f'{path}: the interaction and logical-resize exercise did not complete')
    return report


def gpu_case(name, app, arguments, env, exercise=False):
    diagnostics = ARTIFACTS / f'{name}.json'
    diagnostics.unlink(missing_ok=True)
    run(name, [str(ARTIFACTS / app), *arguments, '--diagnostics', str(diagnostics)], env)
    return check_gpu_report(diagnostics, exercise=exercise)


def unit_tests(name, arguments, env):
    run(name, ['go', 'test', '-buildvcs=false', '-count=1', '-json', '-timeout', '5m', *arguments], env, timeout=600)
    events = [json.loads(line) for line in (ARTIFACTS / f'{name}.log').read_text().splitlines() if line.startswith('{')]
    skipped = [event['Test'] for event in events if event.get('Action') == 'skip' and event.get('Test')]
    if skipped:
        raise RuntimeError(f'{name}: required tests skipped: {skipped}')
    return sum(event.get('Action') == 'pass' and bool(event.get('Test')) for event in events)


def main():
    if sys.platform != 'darwin':
        raise SystemExit('This check requires macOS and a logged-in desktop session.')
    ARTIFACTS.mkdir(parents=True, exist_ok=True)
    summary_path = ARTIFACTS / 'summary.json'
    summary = {'passed': False, 'state': 'running', 'os': platform.mac_ver()[0],
               'architecture': platform.machine()}
    summary_path.write_text(json.dumps(summary, indent=2) + '\n')
    env = {**os.environ, 'CGO_ENABLED': '0', 'EBITENGINE_GRAPHICS_LIBRARY': 'metal'}
    env.pop('FLUIDUI_NATIVE_TESTS', None)
    try:
        run('build', ['go', 'build', '-buildvcs=false', '-o', str(ARTIFACTS), './cmd/...'], env, timeout=600)
        units = unit_tests('gpu-routing-unit-tests', ['.', '-run', '^TestGPURenderer'], env)
        units += unit_tests('gpu-backend-command-unit-tests', ['./gpudraw', './internal/gpudevice', './internal/gpuexport', './cmd/...'], env)
        units += unit_tests('gpu-frame-unit-tests', ['./stage', '-run', '^(TestGPUFrame|TestMissingGPUFrame)'], env)
        native = unit_tests('native-presentation-tests', ['./stage', '-run', '^(TestFinalPresentationPreservesRetinaPixels|TestGlass|TestMotionVertexShader)'],
                            {**env, 'FLUIDUI_NATIVE_TESTS': '1'})
        run('vet', ['go', 'vet', '-buildvcs=false', './...'], env, timeout=600)
        windows = []
        for shape, theme in product(('helix', 'orbit', 'wave', 'wails'), ('dark', 'light')):
            name = f'motion-{shape}-{theme}'
            theme_args = ['--light'] if theme == 'light' else []
            gpu_case(name, 'motion', ['--shape', shape, '--frames', '30', *theme_args], env)
            windows.append(name)
        gpu_case('motion-exercise', 'motion', ['--shape', 'wails', '--exercise'], env, exercise=True)
        windows.append('motion-exercise')
        for view, theme, scale in product(VIEWS, ('light', 'dark'), (1, 2)):
            name = f'gallery-{view}-{theme}-{scale}x'
            arguments = ['-view', view, '-scale', str(scale)]
            if theme == 'dark':
                arguments.append('-dark')
            gpu_case(name, 'gallery', [*arguments, '-frames', '12'], env)
            windows.append(name)
        for scene, scale in product(('controls', 'music', 'optics'), (1, 2)):
            name = f'glass-{scene}-{scale}x'
            gpu_case(name, 'liquid-glass', ['--scene', scene, '--scale', str(scale), '--frames', '12'], env)
            windows.append(name)
        gpu_case('glass-reduced-transparency', 'liquid-glass',
                 ['--scene', 'music', '--reduced-transparency', '--frames', '12'], env)
        windows.append('glass-reduced-transparency')
        summary.update(passed=True, state='passed', unit_tests=units, native_presentation_tests=native,
                       verified_hardware_window_cases=windows,
                       exports_supported=False, export_reason="PNG exports require explicit software graphics, unavailable on macOS",
                       scope='Verified Metal devices, GPU applications, Retina and small shader comparisons; excludes CPU/browser raster comparisons, physical input, window dragging, GPU timing, and pixel fidelity')
        print(f'Passed {len(windows)} Metal window cases and {native} shader/presentation tests; evidence: {ARTIFACTS}')
    except Exception as error:
        summary.update(state='failed', error=str(error))
        raise
    finally:
        summary_path.write_text(json.dumps(summary, indent=2) + '\n')


if __name__ == '__main__':
    main()
