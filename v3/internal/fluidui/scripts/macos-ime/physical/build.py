#!/usr/bin/env python3
"""Compile issue #113 helpers without launching applications or querying user state."""
import argparse
import hashlib
import json
from pathlib import Path
import plistlib
import re
import subprocess
import sys


TARGET = "arm64-apple-macos14.0"
MINIMUM_OS = "14.0"


def build(output):
    tools = Path(__file__).resolve().parent
    reference = tools.parents[2] / "artifacts/macos-ime-context/reference.swift"
    output.mkdir(mode=0o700, parents=True, exist_ok=False)
    bundle = output / "Cocoa Physical IME113.app/Contents"
    (bundle / "MacOS").mkdir(parents=True)
    info = {"CFBundleExecutable": "cocoa-context", "CFBundleIdentifier": "ai.taliesin.fluidui.physical113",
            "CFBundleName": "FluidUI Physical IME113", "CFBundlePackageType": "APPL",
            "LSMinimumSystemVersion": MINIMUM_OS}
    (bundle / "Info.plist").write_bytes(plistlib.dumps(info))
    targets = [
        (tools / "foreground.swift", output / "foreground"),
        (reference, bundle / "MacOS/cocoa-context"),
        (tools.parent / "capture.swift", output / "capture"),
    ]
    receipt = {"issue": 113, "target": TARGET, "applicationsLaunched": 0,
               "sourceOrSettingsChanges": 0, "commands": [], "deployment": {},
               "sourceSHA256": {}, "binariesSHA256": {}}

    def command(args):
        result = subprocess.run(args, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        receipt["commands"].append({"args": args, "exitCode": result.returncode, "output": result.stdout})
        (output / "build-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
        result.check_returncode()
        return result.stdout

    for source, binary in targets:
        receipt["sourceSHA256"][str(source)] = hashlib.sha256(source.read_bytes()).hexdigest()
        command(["/usr/bin/xcrun", "swiftc", "-target", TARGET, "-typecheck", str(source)])
        command(["/usr/bin/xcrun", "swiftc", "-target", TARGET, str(source), "-o", str(binary)])
    helper = output / "input-sources"
    source = tools.parent / "input_sources.m"
    receipt["sourceSHA256"][str(source)] = hashlib.sha256(source.read_bytes()).hexdigest()
    command(["/usr/bin/xcrun", "clang", "-target", TARGET, "-fobjc-arc", "-framework", "AppKit",
             "-framework", "Carbon", str(source), "-o", str(helper)])
    for binary in [target[1] for target in targets] + [helper]:
        name = str(binary.relative_to(output))
        metadata = command(["/usr/bin/xcrun", "vtool", "-show-build", str(binary)])
        if not re.search(r"\bminos\s+14\.0\b", metadata):
            raise RuntimeError("Unexpected deployment target: " + name)
        receipt["deployment"][name] = metadata
        receipt["binariesSHA256"][name] = hashlib.sha256(binary.read_bytes()).hexdigest()
    if plistlib.loads((bundle / "Info.plist").read_bytes())["LSMinimumSystemVersion"] != MINIMUM_OS:
        raise RuntimeError("Bundle deployment target mismatch")
    receipt["bundleMinimumOS"] = MINIMUM_OS
    receipt["passed"] = True
    (output / "build-receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True, help="new exclusive cache directory")
    args = parser.parse_args()
    if sys.platform != "darwin":
        parser.error("compile-only preflight requires macOS")
    build(args.output.resolve())


if __name__ == "__main__":
    main()
