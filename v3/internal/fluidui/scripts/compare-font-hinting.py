#!/usr/bin/env python3
"""Report untouched hinted/unhinted GPU frames against both browser text modes."""
import argparse
import json
from pathlib import Path

from PIL import Image, ImageChops, ImageStat


def metrics(actual, reference):
    if actual.size != reference.size:
        raise ValueError(f"Image dimensions differ: {actual.size} != {reference.size}")
    difference = ImageChops.difference(actual, reference)
    pixels = list(difference.get_flattened_data())
    return {
        "mean_rgb_error": sum(ImageStat.Stat(difference).mean) / 3,
        "max_channel_error": max(extrema[1] for extrema in difference.getextrema()),
        "exact_differing_pixels": sum(pixel != (0, 0, 0) for pixel in pixels),
        "exact_differing_percent": 100 * sum(pixel != (0, 0, 0) for pixel in pixels) / len(pixels),
        "over_one_channel_percent": 100 * sum(max(pixel) > 1 for pixel in pixels) / len(pixels),
    }


def compare(directory, fixtures, scale, dark, transformed):
    suffix = str(dark).lower()
    mode = "-transformed" if transformed else ""
    reference = Image.open(directory / f"font-hinting-{scale}x-browser{mode}-{suffix}.png").convert("RGB")
    images = [Image.open(directory / f"font-hinting-{scale}x-{hint}-{suffix}.png").convert("RGB") for hint in (0, 1)]
    result = {"scale": scale, "dark": dark, "transformed": transformed,
              "unhinted": metrics(images[0], reference), "hinted": metrics(images[1], reference), "rows": []}
    for index, fixture in enumerate(fixtures):
        box = (0, round(index * 56 * scale), round(760 * scale), round((index + 1) * 56 * scale))
        result["rows"].append({"label": fixture["label"],
                               "unhinted": metrics(images[0].crop(box), reference.crop(box)),
                               "hinted": metrics(images[1].crop(box), reference.crop(box))})
    return result


def main():
    root = Path(__file__).resolve().parent.parent
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path, nargs="?", default=root / "artifacts")
    args = parser.parse_args()
    fixtures = json.loads((root.parent.parent / "pkg/fluidui/testdata/font-hinting.json").read_text())
    results = [compare(args.directory, fixtures, scale, dark, transformed)
               for transformed in (False, True) for scale in (1, 1.25, 2) for dark in (False, True)]
    report = {"scope": "12 fixed text rows; no shifted, filtered, or modified comparison images",
              "acceptance": "diagnostic only; does not replace the Forma scene acceptance gate in issue #1",
              "results": results}
    (args.directory / "font-hinting-comparison.json").write_text(json.dumps(report, indent=2) + "\n")
    for result in results:
        print(f"{result['scale']}x dark={result['dark']} transformed={result['transformed']}: "
              f"mean RGB {result['unhinted']['mean_rgb_error']:.5f} -> {result['hinted']['mean_rgb_error']:.5f}; "
              f"exact differing {result['hinted']['exact_differing_percent']:.4f}%")


if __name__ == "__main__":
    main()
