#!/usr/bin/env python3
"""Build an overlay-only ordered-input fixture and run unpaced browser regressions.

The application and engine receive no production test API. Pauses exist only in
explicit cancellation/clipboard reentry controls; semantic input bursts are not
retried or delayed. Startup and full smoke retain their existing action sequence.
"""
import argparse
import functools
import hashlib
import http.server
import json
import os
from pathlib import Path
import shutil
import subprocess
import threading

ROOT = Path(__file__).resolve().parents[1]
FIXTURES = ROOT / "scripts/browser_ordered_tests"


def build(output):
    bundle = output / "bundle"
    output.mkdir(parents=True, exist_ok=True)
    source = ROOT / "cmd/fluidui-web/main_js.go"
    text = source.read_text()
    for marker, replacement in (
        ('switch view := value("view"); view {',
         'switch view := value("view"); view {\ncase "ordered-fields":\napp, err = orderedFields(dark)'),
        ('\tgpu.SetWindowSize(width, height)',
         '\tconfigureOrderedFixture(game, app, value)\n\tgpu.SetWindowSize(width, height)'),
    ):
        if text.count(marker) != 1:
            raise RuntimeError(f"Browser fixture anchor changed: {marker}")
        text = text.replace(marker, replacement)
    target = output / "main_js.go"
    target.write_text(text)
    helper = output / "ordered_fixture_js.go"
    shutil.copyfile(FIXTURES / "fixture.go.txt", helper)
    overlay = output / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {
        str(source): str(target),
        str(source.with_name("ordered_fixture_js.go")): str(helper),
    }}, indent=2))
    env = dict(os.environ, GOFLAGS=f"-overlay={overlay}")
    subprocess.run(["python3", str(ROOT / "scripts/browser.py"), "--output", str(bundle)],
                   cwd=ROOT, env=env, check=True)
    return bundle


def run(output, bundle):
    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), functools.partial(
        http.server.SimpleHTTPRequestHandler, directory=str(bundle)))
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    report = {"wasmSHA256": hashlib.sha256((bundle / "fluidui.wasm").read_bytes()).hexdigest(), "cases": []}
    cases = [(name, FIXTURES / f"{name}.mjs", None) for name in
             ("semantic", "handoff", "repeat", "cancellation", "clipboard", "picker", "virtual-delete", "pointer")]
    cases += [("startup", ROOT / "scripts/browser-startup-smoke.mjs", ROOT / "artifacts/browser-startup-checks"),
              ("smoke", ROOT / "scripts/browser-smoke.mjs", ROOT / "artifacts/browser-checks")]
    try:
        for name, script, artifacts in cases:
            destination = output / name
            destination.mkdir(exist_ok=True)
            env = dict(os.environ, FLUIDUI_WEB_URL=f"http://127.0.0.1:{server.server_port}/",
                       ORDERED_OUTPUT=destination.as_uri() + "/")
            with (destination / "run.log").open("w") as log:
                result = subprocess.run(["node", str(script)], cwd=ROOT, env=env,
                                        stdout=log, stderr=subprocess.STDOUT)
            if artifacts and artifacts.exists():
                shutil.copytree(artifacts, destination, dirs_exist_ok=True)
            report["cases"].append({"name": name, "exit": result.returncode})
            (output / "report.json").write_text(json.dumps(report, indent=2) + "\n")
            print(name, result.returncode, flush=True)
    finally:
        server.shutdown()
        server.server_close()
        thread.join()
    return all(case["exit"] == 0 for case in report["cases"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--build-only", action="store_true")
    args = parser.parse_args()
    output = args.output.resolve()
    bundle = build(output)
    if not args.build_only and not run(output, bundle):
        raise SystemExit(1)


if __name__ == "__main__":
    main()
