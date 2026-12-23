#!/usr/bin/env python3
"""Sample the actual Wails SVG into a deterministic native particle point set.

Run from any directory with Python 3 and ImageMagick built with librsvg. No
browser or GPU is used: librsvg rasterizes the canonical SVG on the CPU at 4x
resolution, and a Halton sequence samples only its opaque filled interiors.
The resulting asset has no runtime dependency on either tool.
"""

from pathlib import Path
import hashlib
import shutil
import struct
import subprocess
import xml.etree.ElementTree as ET


ROOT = Path(__file__).resolve().parents[1]
SOURCE = ROOT / "assets/wails-logo-white-text.svg"
OUTPUT = ROOT / "assets/wails-logo-particles.bin"
COUNT = 16384
SCALE = 4


def halton(index, base):
    result, fraction = 0.0, 1.0
    while index:
        fraction /= base
        result += fraction * (index % base)
        index //= base
    return result


def main():
    executable = shutil.which("magick")
    if executable is None:
        raise SystemExit("ImageMagick with the librsvg RSVG delegate is required")
    formats = subprocess.check_output([executable, "-list", "format"], text=True, timeout=30)
    if "Librsvg SVG renderer" not in formats:
        raise SystemExit("ImageMagick's CPU librsvg RSVG delegate is required")

    viewbox = list(map(float, ET.parse(SOURCE).getroot().attrib["viewBox"].split()))
    if viewbox != [0, 0, 413, 327]:
        raise SystemExit("The source viewBox changed; review the sample normalization")
    width, height = int(viewbox[2]) * SCALE, int(viewbox[3]) * SCALE
    rgba = subprocess.check_output([
        executable, "-background", "none", "-density", str(96 * SCALE),
        "RSVG:" + str(SOURCE), "-depth", "8", "RGBA:-",
    ], timeout=30)
    if len(rgba) != width * height * 4:
        raise SystemExit("Unexpected raster size from librsvg")

    samples, visited = bytearray(), set()
    candidate = white = 0
    while len(samples) < COUNT * 7:
        candidate += 1
        if candidate > COUNT * 256:
            raise SystemExit("The SVG does not contain enough opaque sample locations")
        # The stable prefix gives uniform coverage as the density increases.
        x, y = int(halton(candidate, 2) * width), int(halton(candidate, 3) * height)
        pixel = y * width + x
        red, green, blue, alpha = rgba[pixel * 4:pixel * 4 + 4]
        if alpha != 255 or pixel in visited:
            continue
        visited.add(pixel)
        white += red == green == blue == 255
        # Normalize by the longest viewBox extent, centered with y upwards.
        nx = (2 * (x + .5) - width) / width
        ny = (height - 2 * (y + .5)) / width
        samples.extend(struct.pack("<hhBBB", round(nx * 32767), round(ny * 32767), red, green, blue))

    OUTPUT.write_bytes(samples)
    print(f"{COUNT} interior samples, {white} white, {len(samples)} bytes")
    print(f"SVG SHA-256: {hashlib.sha256(SOURCE.read_bytes()).hexdigest()}")
    print(f"Points SHA-256: {hashlib.sha256(samples).hexdigest()}")


if __name__ == "__main__":
    main()
