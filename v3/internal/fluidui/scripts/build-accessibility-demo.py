#!/usr/bin/env python3
"""Build the local macOS accessibility demo as a Retina-capable .app bundle."""
import argparse
import os
from pathlib import Path
import plistlib
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent.parent
BUNDLE_ID = "dev.fluidui.accessibility-demo"


def build_bundle(destination):
    destination = Path(destination).absolute()
    if destination.suffix != ".app":
        raise ValueError("output must end in .app")
    contents = destination / "Contents"
    metadata = contents / "Info.plist"
    if destination.exists():
        with metadata.open("rb") as stream:
            if plistlib.load(stream).get("CFBundleIdentifier") != BUNDLE_ID:
                raise ValueError("output belongs to a different app")

    destination.parent.mkdir(parents=True, exist_ok=True)
    # Build beside the destination; failure leaves the existing app untouched.
    with tempfile.TemporaryDirectory(prefix=".accessibility-build-", dir=destination.parent) as temporary:
        staging = Path(temporary)
        binary = staging / "accessibility-demo"
        subprocess.run(["go", "build", "-o", str(binary), "./cmd/accessibility"],
                       cwd=ROOT / "wailsui", env=dict(os.environ, CGO_ENABLED="1"), check=True)
        with (staging / "Info.plist").open("wb") as stream:
            plistlib.dump({
                "CFBundleExecutable": binary.name,
                "CFBundleIdentifier": BUNDLE_ID,
                "CFBundleName": "FluidUI Accessibility",
                "CFBundleDisplayName": "FluidUI Accessibility",
                "CFBundlePackageType": "APPL",
                "CFBundleVersion": "1",
                "NSHighResolutionCapable": True,
            }, stream)
        executables = contents / "MacOS"
        executables.mkdir(parents=True, exist_ok=True)
        binary.replace(executables / binary.name)
        (staging / "Info.plist").replace(metadata)
    return destination


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, default=ROOT / "artifacts/FluidUI Accessibility.app")
    args = parser.parse_args()
    if sys.platform != "darwin":
        parser.error("the native accessibility demo currently supports macOS only")
    try:
        app = build_bundle(args.output)
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        parser.exit(1, f"Build failed: {error}\n")
    print(app)


if __name__ == "__main__":
    main()
