#!/usr/bin/env python3
"""Build engine-backed touch controls without adding test APIs to production.

The overlay adds fixture-only queue access and an actual Ebitengine loop. Native
MobileSafari keyboard proof remains a separate XCTest run; these controls check
routing, receipts, exact owners and deferred session cancellation.
"""
import argparse
import json
import os
from pathlib import Path
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT / "scripts/browser_touch_tests"
FILES = {
    "host_helpers.go.txt": "gpu/fluid_touch_audit.go",
    "ui_helpers.go.txt": "gpu/internal/ui/fluid_touch_audit.go",
    "textinput_helpers.go.txt": "gpu/textinput/fluid_activation_audit.go",
    "touch_events_test.go.txt": "stage/browser_touch_events_test.go",
    "touch_sync_test.go.txt": "stage/browser_touch_sync_test.go",
    "loop_test.go.txt": "stage/browser_touch_loop_test.go",
}


def build(output):
    output.mkdir(parents=True, exist_ok=True)
    replacements = {}
    for fixture, name in FILES.items():
        target = output / name
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(FIXTURES / fixture, target)
        replacements[str(ROOT / name)] = str(target)
    # Replace only TestMain's declaration; retain all existing fixture helpers.
    source = ROOT / "stage/presentation_test.go"
    text = source.read_text(encoding="utf-8")
    marker = "func TestMain(m *testing.M) {"
    if text.count(marker) != 1:
        raise RuntimeError("presentation TestMain contract changed")
    target = output / "stage/presentation_test.go"
    target.write_text(text.replace(marker, "func nativeTestMain(m *testing.M) {"), encoding="utf-8")
    replacements[str(source)] = str(target)
    overlay = output / "overlay.json"
    overlay.write_text(json.dumps({"Replace": replacements}, indent=2), encoding="utf-8")
    env = dict(os.environ, GOOS="js", GOARCH="wasm")
    subprocess.run(["go", "test", "-c", "-overlay", str(overlay), "./stage",
                    "-o", str(output / "touch-controls.test.wasm")], cwd=ROOT, env=env, check=True)
    goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
    shutil.copyfile(Path(goroot) / "lib/wasm/wasm_exec.js", output / "wasm_exec.js")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--build-only", action="store_true")
    args = parser.parse_args()
    output = args.output.resolve()
    build(output)
    if not args.build_only:
        subprocess.run(["node", str(ROOT / "scripts/browser-touch-activation-tests.mjs"),
                        str(output)], check=True)


if __name__ == "__main__":
    main()
