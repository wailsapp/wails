#!/usr/bin/env python3
"""Put a macOS window frame around screenshots of whole windows.

    python3 scripts/macframe.py [--title TEXT] [--inset BAR] [--scale N] [--look L] FILE...

Each FILE is a screenshot of a window's contents, named ...-light.* or ...-dark.*,
which chooses the frame's appearance (or give --look light|dark). It is replaced by
the same picture inside a window: a title bar with the traffic lights (and the
title, if given), rounded corners, a hairline edge and a soft shadow on a
transparent background.

--inset BAR is for a window whose own top bar is its title bar, as Constructor's is
on macOS: no title bar is added, and the traffic lights are drawn centred in the
first BAR logical pixels of the picture, which must have left room for them.

--scale is the picture's pixels per logical pixel (1 by default).

The frame is drawn at four times the picture's size and reduced with a box filter,
so its circles, corners and hairlines are smooth while the screenshot's own pixels
come through unchanged.

A picture that is already framed (its corner is transparent) is left alone, so the
script can be run again over a folder. To frame again, start from the unframed
capture.
"""
import argparse
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

SS = 4  # supersampling: the frame is drawn at this many times the picture's size

# The traffic lights, as macOS draws them: 12 pt across, 20 pt apart, the first
# centred 20 pt from the window's left edge. Fill and edge, for close, minimise
# and zoom, in the light and dark appearances.
LIGHTS = {
    "light": [((255, 95, 87), (226, 70, 63)), ((254, 188, 46), (225, 161, 22)), ((40, 200, 64), (20, 174, 42))],
    "dark": [((255, 95, 87), (255, 118, 111)), ((254, 188, 46), (255, 204, 94)), ((40, 200, 64), (84, 214, 102))],
}
LOOK = {
    "light": dict(bar=(232, 232, 232), bar_edge=(212, 212, 212), edge=(0, 0, 0, 56), title=(76, 76, 76),
                  ambient=70, contact=50),
    "dark": dict(bar=(44, 44, 48), bar_edge=(18, 18, 20), edge=(255, 255, 255, 34), title=(222, 222, 226),
                 ambient=150, contact=110),
}
TITLE_BAR, RADIUS = 28, 10
FONT = Path(__file__).resolve().parents[3] / "v3/internal/fluidui/assets/Inter.ttf"


def appearance(path, look=None):
    if look:
        return look
    stem = path.stem
    if stem.endswith("-dark"):
        return "dark"
    if stem.endswith("-light"):
        return "light"
    sys.exit(f"{path}: the name must end in -light or -dark, or give --look")


def font(size):
    for name in (str(FONT), "Inter.ttf", "DejaVuSans.ttf"):
        try:
            f = ImageFont.truetype(name, size)
            try:
                f.set_variation_by_axes([590])  # semibold, as a title bar's
            except Exception:
                pass
            return f
        except OSError:
            continue
    return ImageFont.load_default()


def lights(draw, look, cy, u):
    """Draws the three lights centred on cy, where u is one point in pixels."""
    r = 6 * u
    for i, (fill, edge) in enumerate(LIGHTS[look]):
        cx = 20 * u + i * 20 * u
        draw.ellipse((cx - r, cy - r, cx + r, cy + r), fill=edge)
        inner = r - 0.5 * u  # a half-point ring of the edge colour
        draw.ellipse((cx - inner, cy - inner, cx + inner, cy + inner), fill=fill)


def frame(path, title, inset, scale, look_name=None):
    src = Image.open(path).convert("RGBA")
    if src.getpixel((0, 0))[3] == 0:
        print(f"{path}: already framed")
        return
    look_key = appearance(path, look_name)
    look = LOOK[look_key]
    ss = SS if scale < 2 else 2  # a 2x picture is already fine; this keeps it quick
    u = scale * ss  # one point, in pixels of the big canvas
    w, h = src.width * ss, src.height * ss
    bar = 0 if inset else round(TITLE_BAR * u)

    # The window: title bar and contents, at SS times the size. The contents are
    # enlarged by repeating pixels, so reducing with a box filter gives them back.
    window = Image.new("RGBA", (w, h + bar), look["bar"] + (255,))
    window.paste(src.resize((w, h), Image.NEAREST), (0, bar))
    d = ImageDraw.Draw(window)
    if bar:
        d.rectangle((0, bar - u, w, bar), fill=look["bar_edge"])
        if title:
            f = font(round(13 * u))
            tw = d.textlength(title, font=f)
            d.text(((w - tw) / 2, bar / 2), title, font=f, fill=look["title"], anchor="lm")
        lights(d, look_key, bar / 2, u)
    else:
        lights(d, look_key, inset * u / 2, u)

    # Round the corners, then draw the hairline edge just inside them.
    radius = RADIUS * u
    mask = Image.new("L", window.size, 0)
    ImageDraw.Draw(mask).rounded_rectangle((0, 0, window.width - 1, window.height - 1), radius, fill=255)
    window.putalpha(mask)
    edge = Image.new("RGBA", window.size, (0, 0, 0, 0))
    ImageDraw.Draw(edge).rounded_rectangle((0, 0, window.width - 1, window.height - 1), radius,
                                           outline=look["edge"], width=max(1, round(u / 2)))
    window = Image.alpha_composite(window, edge)

    # Reduce to the picture's own scale, then lay it on its shadow.
    window = window.resize((window.width // ss, window.height // ss), Image.BOX)
    pt = scale
    margin = round((20 if src.width < 600 * scale else 40) * pt)
    out = Image.new("RGBA", (window.width + 2 * margin, window.height + 2 * margin), (0, 0, 0, 0))
    r = round(RADIUS * pt)
    for alpha, blur, drop in ((look["ambient"], margin * 0.45, margin * 0.25), (look["contact"], 1.5 * pt, 0.5 * pt)):
        layer = Image.new("RGBA", out.size, (0, 0, 0, 0))
        ImageDraw.Draw(layer).rounded_rectangle(
            (margin, margin + drop, margin + window.width - 1, margin + window.height - 1 + drop), r, fill=(0, 0, 0, alpha))
        out = Image.alpha_composite(out, layer.filter(ImageFilter.GaussianBlur(blur)))
    out.alpha_composite(window, (margin, margin))
    if path.suffix.lower() == ".webp":
        out.save(path, "WEBP", quality=90, method=6)
    else:
        out.save(path)
    print(f"{path}: framed, {out.width}x{out.height}")


def main():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--title", default="")
    p.add_argument("--inset", type=float, default=0)
    p.add_argument("--scale", type=float, default=1)
    p.add_argument("--look", choices=["light", "dark"], help="the frame's look, for a picture not named for one")
    p.add_argument("files", nargs="+", type=Path)
    a = p.parse_args()
    for f in a.files:
        frame(f, a.title, a.inset, a.scale, a.look)


if __name__ == "__main__":
    main()
