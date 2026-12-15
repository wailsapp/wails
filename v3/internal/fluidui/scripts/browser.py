#!/usr/bin/env python3
"""Build the pinned Go/WASM FluidUI demo and optionally serve it locally."""
import argparse
import functools
import http.server
import os
from pathlib import Path
import shutil
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--serve", action="store_true")
    parser.add_argument("--tests", action="store_true", help="also build browser Clipboard API tests")
    parser.add_argument("--port", type=int, default=8840)
    parser.add_argument("--bind", default="127.0.0.1")
    parser.add_argument("--output", type=Path, default=Path("artifacts/browser"))
    args = parser.parse_args()
    root = Path(__file__).resolve().parent.parent
    output = (root / args.output).resolve()
    output.mkdir(parents=True, exist_ok=True)
    environment = dict(os.environ, GOOS="js", GOARCH="wasm", CGO_ENABLED="0")
    subprocess.run(["go", "build", "-o", str(output / "fluidui.wasm"), "./cmd/fluidui-web"],
                   cwd=root, env=environment, check=True)
    goroot = Path(subprocess.check_output(["go", "env", "GOROOT"], cwd=root, text=True).strip())
    shutil.copy2(goroot / "lib/wasm/wasm_exec.js", output / "wasm_exec.js")
    # Homebrew moves the distribution license one directory above GOROOT.
    license_path = goroot / "LICENSE"
    if not license_path.is_file():
        license_path = goroot.parent / "LICENSE"
    if not license_path.is_file():
        license_path = root / "web/GO-LICENSE"
    shutil.copy2(license_path, output / "GO-LICENSE")
    for source, name in (("OFL.txt", "Noto-CJK-OFL.txt"), ("SOURCE.txt", "Noto-CJK-SOURCE.txt")):
        shutil.copy2(root / "assets/cjk" / source, output / name)
    for name in ("index.html", "boot.js"):
        shutil.copy2(root / "web" / name, output / name)
    if args.tests:
        for name in ("same", "plain"):
            shutil.copy2(root / f"scripts/android-cjk-{name}.html", output / f"control-{name}.html")
        subprocess.run(["go", "test", "-c", "-o", str(output / "clipboard-test.wasm"), "./internal/clipboard"],
                       cwd=root, env=environment, check=True)
        for name in ("test.html", "test.js"):
            shutil.copy2(root / "web" / name, output / name)
    print(f"Browser build: {output}", flush=True)
    if args.serve:
        handler = functools.partial(http.server.SimpleHTTPRequestHandler, directory=str(output))
        with http.server.ThreadingHTTPServer((args.bind, args.port), handler) as server:
            print(f"Open http://{args.bind}:{server.server_port}/", flush=True)
            try:
                server.serve_forever()
            except KeyboardInterrupt:
                pass


if __name__ == "__main__":
    main()
