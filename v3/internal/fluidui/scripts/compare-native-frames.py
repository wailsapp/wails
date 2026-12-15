#!/usr/bin/env python3
"""Compare existing Forma captures; this script never launches a renderer."""

import argparse
import base64
import html
import io
import json
import shutil
from pathlib import Path

from PIL import Image, ImageChops


TEXT_REGIONS = {
    "brand": (74, 20, 160, 55),
    "header_caption": (198, 20, 410, 55),
    "main_title": (228, 125, 520, 162),
    "inspector_heading": (1088, 104, 1318, 129),
    "spread_label": (1088, 198, 1200, 226),
    "twist_label": (1088, 265, 1200, 293),
    "particles_label": (1088, 332, 1200, 360),
    "speed_label": (1088, 435, 1200, 463),
    "sidebar_title": (36, 270, 180, 300),
    "footer_status": (38, 849, 600, 877),
}


def read_png(path):
    with Image.open(path) as image:
        if image.format != "PNG":
            raise ValueError(f"Expected PNG input: {path}")
        image.load()
        return image.convert("RGBA")


def maximum_channel(image):
    channels = image.split()
    return ImageChops.lighter(ImageChops.lighter(channels[0], channels[1]),
                              ImageChops.lighter(channels[2], channels[3]))


def metrics(reference, candidate):
    difference = ImageChops.difference(reference, candidate)
    pixels = reference.width * reference.height
    histogram = maximum_channel(difference).histogram()
    channel_means = [sum(value * count for value, count in enumerate(channel.histogram())) / pixels
                     for channel in difference.split()]
    counts = {str(threshold): sum(histogram[threshold + 1:]) for threshold in (0, 2, 8)}
    return {
        "pixels": pixels,
        "different_pixels": counts["0"],
        "pixels_max_channel_error_gt": counts,
        "percent_max_channel_error_gt": {key: count * 100 / pixels for key, count in counts.items()},
        "mean_absolute_error_rgba": sum(channel_means) / 4,
        "mean_absolute_error_rgb": sum(channel_means[:3]) / 3,
        "mean_absolute_error_channels": dict(zip("RGBA", channel_means)),
        "maximum_channel_error": max(index for index, count in enumerate(histogram) if count),
    }


def compare(reference, candidate, regions):
    return {"whole_frame": metrics(reference, candidate), "text_regions": {
        name: {"box_xyxy": list(box), **metrics(reference.crop(box), candidate.crop(box))}
        for name, box in regions.items()}}


def data_uri(image):
    encoded = io.BytesIO()
    image.save(encoded, format="PNG")
    return "data:image/png;base64," + base64.b64encode(encoded.getvalue()).decode("ascii")


def image_tag(image, zoom=1, css=""):
    return f'<img class="{css}" width="{image.width * zoom}" height="{image.height * zoom}" src="{data_uri(image)}" alt="Captured renderer pixels">'


def comparison_figures(reference, candidate, baseline=None, zoom=1):
    figures = f'<figure><figcaption>CPU Skia reference</figcaption>{image_tag(reference, zoom)}</figure>'
    if baseline is not None:
        figures += f'<figure><figcaption>GPU before · software driver</figcaption>{image_tag(baseline, zoom)}</figure>'
    figures += '<figure><figcaption>GPU after · software driver <span class="toggle-note"></span></figcaption>'
    figures += image_tag(candidate, zoom, "after") + image_tag(reference, zoom, "reference-copy") + '</figure>'
    return '<div class="comparison">' + figures + '</div>'


def metric_summary(result):
    percentages = result["percent_max_channel_error_gt"]
    return (f'Changed pixels: {percentages["0"]:.3f}% · max channel error &gt;2: {percentages["2"]:.3f}% · '
            f'&gt;8: {percentages["8"]:.3f}% · mean absolute RGB error: {result["mean_absolute_error_rgb"]:.4f}/255')


def write_html(path, reference, candidate, baseline, report, regions, difference):
    content = ['<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width">',
               '<title>Forma native renderer pixel comparison</title><style>',
               'body{font:14px system-ui,sans-serif;background:#101318;color:#e9edf2;margin:24px}h1{font-size:24px}',
               'p{line-height:1.6;color:#c8d0dd}.comparison{display:flex;gap:20px;align-items:start;overflow:auto}',
               'figure{margin:0;flex:none}figcaption{padding:8px 0;color:#d6ddeb}img{display:block;image-rendering:pixelated}',
               '.full figure{flex:1;min-width:360px}.full img{width:100%;height:auto;image-rendering:auto}',
               'section{border-top:1px solid #333b46;margin-top:28px;padding-top:12px}button{padding:10px;cursor:pointer}',
               '.reference-copy{display:none}.reference .after{display:none}.reference .reference-copy{display:block}',
               '.reference .toggle-note:after{content:"(CPU overlay shown)"}code{color:#c3d9ff}</style>',
               '<h1>Forma: CPU reference vs GPU shader output</h1>',
               '<p>These are actual PNG captures. GPU shader captures here use a <strong>software graphics driver</strong>; '
               'this report is not hardware GPU readback or a performance benchmark. Pixels are compared as decoded RGBA bytes, '
               'without alignment, rescaling, color correction, or masking. A pixel differs when any RGBA channel exceeds the stated threshold.</p>',
               '<p>Text crops use fixed 1360×880, scale-1 Forma coordinates. They include the surrounding background. '
               'Animation, theme, viewport, state, and text must match for a meaningful comparison.</p>',
               '<button id="toggle">Toggle right-hand images between GPU and CPU (T)</button>',
               '<p>' + metric_summary(report["after"]["whole_frame"]) + '</p>']
    if baseline is not None:
        content += ['<p>Before: ' + metric_summary(report["before"]["whole_frame"]) + '</p>']
    content += ['<div class="full">', comparison_figures(reference, candidate, baseline), '</div>']
    for name, box in regions.items():
        before = baseline.crop(box) if baseline is not None else None
        content += [f'<section><h2>{html.escape(name.replace("_", " "))}</h2><p><code>{box}</code> · 4× nearest-neighbor enlargement<br>',
                    metric_summary(report["after"]["text_regions"][name]), '</p>',
                    comparison_figures(reference.crop(box), candidate.crop(box), before, 4), '</section>']
        if baseline is not None:
            content += ['<p>Before: ' + metric_summary(report["before"]["text_regions"][name]) + '</p>']
    content += ['<section><h2>Amplified maximum-channel error</h2><p>Black means identical. '
                'Orange intensity is 8× the largest absolute RGBA channel difference, clipped at 255.</p><div class="full">',
                '<figure>' + image_tag(difference) + '</figure></div></section>',
                '<script>function toggle(){document.body.classList.toggle("reference")}',
                'document.getElementById("toggle").onclick=toggle;',
                'document.addEventListener("keydown",e=>{if(e.key.toLowerCase()==="t")toggle()});</script></html>']
    path.write_text("\n".join(content), encoding="utf-8")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cpu", required=True, type=Path)
    parser.add_argument("--gpu", required=True, type=Path)
    parser.add_argument("--baseline", type=Path, help="Optional GPU-before capture")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    try:
        reference, candidate = read_png(args.cpu), read_png(args.gpu)
        baseline = read_png(args.baseline) if args.baseline else None
        if reference.size != candidate.size or (baseline is not None and reference.size != baseline.size):
            raise ValueError("Input dimensions differ; captures must match exactly")
        regions = TEXT_REGIONS if reference.size == (1360, 880) else {}
        report = {"dimensions": list(reference.size), "pixel_format": "RGBA8", "shader_capture_driver": "software",
                  "text_region_profile": "Forma 1360x880 scale 1" if regions else "not applicable at this size",
                  "inputs": {"cpu": str(args.cpu.resolve()), "gpu": str(args.gpu.resolve())},
                  "after": compare(reference, candidate, regions)}
        if baseline is not None:
            report["inputs"]["baseline"] = str(args.baseline.resolve())
            report["before"] = compare(reference, baseline, regions)
        input_paths = set(report["inputs"].values())
        for key, source in report["inputs"].items():
            target = str((args.output / f"{key}.png").resolve())
            if target in input_paths and target != source:
                raise ValueError("Output filenames would overwrite another input capture")
        args.output.mkdir(parents=True, exist_ok=True)
        for key, source in report["inputs"].items():
            target = args.output / f"{key}.png"
            if Path(source).resolve() != target.resolve():
                shutil.copyfile(source, target)  # Preserve original PNG bytes.
        maximum = maximum_channel(ImageChops.difference(reference, candidate))
        difference = Image.merge("RGB", (maximum.point(lambda n: min(255, n * 8)),
                                          maximum.point(lambda n: min(255, n * 2)), Image.new("L", reference.size)))
        difference.save(args.output / "difference.png")
        (args.output / "report.json").write_text(json.dumps(report, indent=2) + "\n", encoding="utf-8")
        write_html(args.output / "index.html", reference, candidate, baseline, report, regions, difference)
        print(json.dumps({"report": str(args.output / "report.json"), "html": str(args.output / "index.html"),
                          "whole_frame": report["after"]["whole_frame"]}, indent=2))
    except (OSError, ValueError) as error:
        parser.error(str(error))


if __name__ == "__main__":
    main()
