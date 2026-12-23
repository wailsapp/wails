#!/usr/bin/env python3
"""Record the Motion guide's pictures as looping GIFs, from the guide's own code.

Builds the guide's tagged blocks into one project, runs it once for each picture with
WAILS_FLUIDUI_MCP set, and with show_input on moves a pointer to the example's buttons and
presses them through the automation server while start_video records what the GPU draws, then crops each recording to what moved and
writes a GIF that plays, holds its last frame for HOLD seconds, and plays again, or
for a field that never stops, plays straight on.

Needs a desktop session with a GPU, Go, ffmpeg and Pillow, and a wails3 built from
this checkout. The windows follow the desktop's appearance, so set it to dark first, as
the pictures are. Run it from anywhere:

    python3 v3/internal/fluidui/scripts/motion-gifs.py --wails3 "$(command -v wails3)"

Only someone changing the pictures needs this. Nobody using the toolkit does.
"""

import argparse
import json
import os
from pathlib import Path
import re
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request

from PIL import Image, ImageChops

ROOT = Path(__file__).resolve().parents[4]
GUIDE = ROOT / "docs/mpress/content/experimental/fluidui/motion"
ASSETS = ROOT / "docs/mpress/static/assets/guides/motion"
BLOCK = re.compile(r"<!-- compile: ([a-z]+) -->\n```go\n(.*?)```\n", re.S)
FPS = 30   # what start_video records
GIF_FPS = 25
HOLD = 3.0  # seconds the last frame stays before the loop starts again

# Each picture: the scene the app shows, the window, and what to do while recording.
# ("click", id) presses a widget, ("type", id, text) types into one, ("wait", seconds)
# lets the motion play. A scene in MOUNTED_LATE appears while recording, so its entrance
# is in the picture.
PICTURES = {
    "preset": ("animate", (520, 300), [("wait", .4), ("click", "shake"), ("wait", 1.4)]),
    "exit": ("remove", (560, 320), [("wait", .4), ("click", "drop"), ("wait", .9), ("click", "add"), ("wait", .9)]),
    "visible": ("visible", (520, 300), [("wait", .4), ("click", "toggle"), ("wait", .9), ("click", "toggle"), ("wait", 1.3)]),
    "iris": ("transition", (520, 300), [("wait", .4), ("click", "details-toggle"), ("wait", .9), ("click", "details-toggle"), ("wait", .9)]),
    "effects": ("effects", (720, 300), [("wait", .4), ("click", "effects-toggle"), ("wait", 1.1), ("click", "effects-toggle"), ("wait", 1.1)]),
    "shader": ("shader", (520, 300), [("wait", .4), ("click", "wave"), ("wait", 1.0), ("click", "wave"), ("wait", 1.0)]),
    "morph": ("states", (560, 380), [("wait", .4), ("click", "grow"), ("wait", .9), ("click", "shrink"), ("wait", .9)]),
    "shared": ("shared", (620, 300), [("type", "traveller", "Ada"), ("wait", .3), ("click", "move"), ("wait", 1.1)]),
    "structural": ("structural", (520, 300), [("wait", .4), ("click", "combine"), ("wait", 1.0)]),
    "text": ("text", (620, 200), [("mount",), ("wait", 1.6)]),
    "wipe": ("wipe", (520, 220), [("mount",), ("wait", 1.4)]),
    "particles": ("particles", (720, 380), [("wait", 2.4)]),
    "glass": ("glass", (720, 400), [("wait", 9.6)]),
    "view-morph": ("viewmorph", (620, 320), [("wait", .4), ("click", "view-state"), ("wait", .9), ("click", "view-state"), ("wait", .9)]),
}
MOUNTED_LATE = {"text", "wipe"}
# A field that moves everywhere at once makes a large GIF at full rate: these are played
# at a lower rate, with fewer colours.
LIGHTER = {"particles": (15, 64), "glass": (15, 64)}
# A field that never stops plays straight on into its loop, with no hold.
HOLDS = {"glass": 0}

# Scenes of the guide's own that are not one block: the transition table's effects, and
# the view's morph, which a view compiles to the same morph as this.
EXTRA = r'''
func effects() ui.Element {
	shown := ui.NewProperty(true)
	effect := func(id, label string, e ui.TransitionEffect) ui.Element {
		return tile(id, label).WithComponentTransition(ui.ComponentTransitionSpec{
			Effect: e, Timing: ui.Transition{Duration: .8, Easing: ui.EaseInOut},
		}).BindVisible(shown)
	}
	return ui.FlexColumn("effects-page",
		ui.FlexRow("effects-row", effect("dissolve", "Dissolve", ui.TransitionDissolve),
			effect("pixelate", "Pixelate", ui.TransitionPixelate), effect("ripple", "Ripple", ui.TransitionRipple)).Gap(12),
		ui.Button("effects-toggle", "Toggle").OnClick(func() { shown.Set(!shown.Get()) }),
	).Gap(12)
}

func viewmorph() ui.Element {
	look := ui.NewProperty("small")
	panel := ui.NewFlex("panel", ui.FlexStyle{Width: ui.Px(220), Height: ui.Px(90), Padding: ui.AllEdges(14), NoShrink: true},
		ui.Text("panel-text", "A morph between view states"),
	).WithSurface(ui.SurfaceStyle{Radius: 10, Fill: ui.Paint{Color: color.NRGBA{R: 0x3b, G: 0x4c, B: 0xca, A: 255}}})
	return ui.FlexColumn("view-page",
		panel.WithMorphStates(ui.MorphStates{
			Initial: "small",
			Timing:  ui.Transition{Duration: .6, Easing: ui.EaseInOut},
			States: map[string]func(*ui.ComponentMorph){
				"small": nil,
				"large": func(m *ui.ComponentMorph) {
					part := m.Part("panel")
					part.Flex.Width, part.Flex.Height = ui.Px(460), ui.Px(170)
					part.Surface.Radius = 40
					part.Surface.Fill = ui.Paint{Color: color.NRGBA{R: 0xd6, G: 0x46, B: 0x78, A: 255}}
					faded := .6
					m.Part("panel-text").Opacity = &faded
				},
			},
		}).BindMorphState(look),
		ui.Button("view-state", "Change state").OnClick(func() {
			if look.Get() == "small" {
				look.Set("large")
			} else {
				look.Set("small")
			}
		}),
	).Gap(12)
}
'''


def run(cmd, **kw):
    subprocess.run(cmd, check=True, **kw)


def blocks():
    found = {}
    for page in sorted(GUIDE.glob("*.md")):
        for name, code in BLOCK.findall(page.read_text(encoding="utf-8")):
            found[name] = code
    return found


def make_project(wails3, work):
    run([wails3, "init", "-n", "motionshots", "-t", "fluid-starter", "--no-git"], cwd=work, stdout=subprocess.DEVNULL)
    project = work / "motionshots"
    code = blocks()
    setup = code.pop("setup")
    setup = re.sub(r"func content\(\) ui\.Element \{.*?\n\}", "func content() ui.Element { return sceneContent() }", setup, flags=re.S)
    setup = setup.replace("Width: 640, Height: 400", "Width: sceneSize(\"MOTION_WIDTH\"), Height: sceneSize(\"MOTION_HEIGHT\")")
    (project / "main.go").write_text(setup)
    header = "package main\n\nimport (\n\t\"image/color\"\n\n\t\"github.com/wailsapp/wails/v3/pkg/fluidui\"\n\t\"github.com/wailsapp/wails/v3/pkg/fluidui/animations\"\n)\n\nvar _ = animations.NewProps\nvar _ = color.NRGBA{}\nvar _ ui.Element\n\n"
    scenes = []
    for name, body in code.items():
        if f"func {name}() ui.Element {{" in body:
            (project / f"block_{name}.go").write_text(header + body)
            scenes.append(name)
    (project / "block_extra.go").write_text(header + EXTRA)
    scenes += ["effects", "viewmorph"]
    table = "".join(f"\t{n!r}: {n},\n".replace("'", '"') for n in scenes)
    late = "".join(f"\t{n!r}: true,\n".replace("'", '"') for n in MOUNTED_LATE)
    (project / "scene.go").write_text(f'''package main

import (
	"os"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var scenes = map[string]func() ui.Element{{
{table}}}

var mountedLate = map[string]bool{{
{late}}}

func sceneSize(key string) int {{
	n, _ := strconv.Atoi(os.Getenv(key))
	return n
}}

// sceneContent is the one example MOTION_SCENE names. One whose motion plays as it
// appears waits for MOTION_MOUNT_AFTER seconds, so that the recording sees it come.
func sceneContent() ui.Element {{
	name := os.Getenv("MOTION_SCENE")
	build := scenes[name]
	if !mountedLate[name] {{
		return ui.FlexColumn("scene-root", build()).Padding(24)
	}}
	after, _ := strconv.ParseFloat(os.Getenv("MOTION_MOUNT_AFTER"), 64)
	time.AfterFunc(time.Duration(after*float64(time.Second)), func() {{
		screen.Post(func() {{ _ = screen.AddChildTree("scene-root", build()) }})
	}})
	return ui.FlexColumn("scene-root").Padding(24)
}}
''')
    run(["go", "mod", "tidy"], cwd=project)
    run(["go", "build", "-o", "motionshots", "."], cwd=project)
    return project / "motionshots"


class MCP:
    def __init__(self, port):
        self.url, self.sid, self.n = f"http://127.0.0.1:{port}/mcp", None, 0

    def call(self, method, params):
        self.n += 1
        headers = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}
        if self.sid:
            headers["Mcp-Session-Id"] = self.sid
        req = urllib.request.Request(self.url, json.dumps({"jsonrpc": "2.0", "id": self.n, "method": method, "params": params}).encode(), headers)
        with urllib.request.urlopen(req, timeout=60) as r:
            self.sid = r.headers.get("Mcp-Session-Id") or self.sid
            body = r.read().decode()
        if body.startswith("event:") or "data:" in body[:20]:
            body = [l[5:] for l in body.splitlines() if l.startswith("data:")][-1]
        reply = json.loads(body)
        if "error" in reply:
            raise RuntimeError(reply["error"])
        return reply["result"]

    def tool(self, name, arguments=None):
        result = self.call("tools/call", {"name": name, "arguments": arguments or {}})
        if result.get("isError"):
            raise RuntimeError(f"{name}: {result}")
        for part in result.get("content", []):
            if part.get("type") == "text":
                try:
                    return json.loads(part["text"])
                except json.JSONDecodeError:
                    return part["text"]
        return result


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def widget_centre(tree, wid):
    """The centre of a widget in the inspected tree, by its ID."""
    stack = [tree]
    while stack:
        node = stack.pop()
        if isinstance(node, dict):
            if node.get("id") == wid and isinstance(node.get("bounds"), dict):
                b = {k.lower(): v for k, v in node["bounds"].items()}  # zero fields are left out
                return b.get("x", 0) + b.get("w", 0) / 2, b.get("y", 0) + b.get("h", 0) / 2
            stack.extend(node.values())
        elif isinstance(node, list):
            stack.extend(node)
    raise KeyError(f"no widget {wid!r} on screen")


def record(app, picture, work):
    scene, (w, h), steps = PICTURES[picture]
    port = free_port()
    env = dict(os.environ, WAILS_FLUIDUI_MCP=f"127.0.0.1:{port}", MOTION_SCENE=scene,
               MOTION_WIDTH=str(w), MOTION_HEIGHT=str(h), MOTION_MOUNT_AFTER="2.5")
    proc = subprocess.Popen([str(app)], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, start_new_session=True)
    try:
        mcp = MCP(port)
        for _ in range(120):
            try:
                mcp.call("initialize", {"protocolVersion": "2025-03-26", "capabilities": {}, "clientInfo": {"name": "motion-gifs", "version": "1"}})
                break
            except OSError:
                time.sleep(.25)
        time.sleep(1.2)  # the window open and settled
        pressing = any(step[0] in ("click", "type") for step in steps)
        if pressing:
            # A pointer that glides to what it presses, and shows the press, as a person's
            # would. It rests at the lower right to begin with.
            mcp.tool("input", {"events": [{"type": "move", "x": w * .72, "y": h * .8}]})
            mcp.tool("show_input", {"enabled": True})
        started = time.monotonic()
        mcp.tool("start_video", {"fps": FPS, "max_seconds": 20})
        for step in steps:
            if step[0] == "wait":
                time.sleep(step[1])
            elif step[0] == "mount":
                # MOTION_MOUNT_AFTER counts from the window opening.
                time.sleep(max(0, 2.5 - 1.2 - (time.monotonic() - started)) + .15)
            elif step[0] in ("click", "type"):
                x, y = widget_centre(mcp.tool("inspect"), step[1])
                mcp.tool("input", {"events": [{"type": "move", "x": x, "y": y, "duration_ms": 450}]})
                time.sleep(.25)  # long enough to see what the pointer is over
                events = [{"type": "click", "x": x, "y": y}]
                if step[0] == "type":
                    events.append({"type": "text", "text": step[2]})
                mcp.tool("input", {"events": events})
        video = Path(mcp.tool("stop_video")["path"])
        # The capture folder goes with the application, so keep a copy first.
        kept = work / f"{picture}.avi"
        shutil.copyfile(video, kept)
        return kept
    finally:
        os.killpg(proc.pid, signal.SIGTERM)
        proc.wait(timeout=10)


def frames_of(video, work):
    folder = work / video.stem
    folder.mkdir()
    run(["ffmpeg", "-loglevel", "error", "-i", str(video), str(folder / "f%05d.png")])
    return sorted(folder.glob("f*.png"))


def crop_box(frames, pad=20):
    """What is not the window's background in any frame, with room around it."""
    first = Image.open(frames[0]).convert("RGB")
    background = Image.new("RGB", first.size, first.getpixel((2, first.height - 3)))
    box = None
    for path in frames[::2]:
        diff = ImageChops.difference(Image.open(path).convert("RGB"), background).convert("L").point(lambda v: 255 if v > 12 else 0)
        b = diff.getbbox()
        if b:
            box = b if box is None else (min(box[0], b[0]), min(box[1], b[1]), max(box[2], b[2]), max(box[3], b[3]))
    if box is None:
        return (0, 0, first.width, first.height)
    return (max(0, box[0] - pad), max(0, box[1] - pad), min(first.width, box[2] + pad), min(first.height, box[3] + pad))


def trim_still_start(frames, keep=.3):
    """Drop what comes before anything moves, keeping a moment of stillness."""
    first = Image.open(frames[0]).convert("RGB")
    for i, path in enumerate(frames):
        if ImageChops.difference(Image.open(path).convert("RGB"), first).getbbox():
            return frames[max(0, i - int(keep * FPS)):]
    return frames


def hold_last_frame(gif, seconds):
    """Set the last frame's delay, in hundredths, in its Graphic Control Extension."""
    data = bytearray(gif.read_bytes())
    at = data.rfind(b"\x21\xf9\x04")
    if at < 0:
        raise RuntimeError(f"{gif} has no frame delays")
    delay = int(seconds * 100)
    data[at + 4], data[at + 5] = delay & 0xFF, delay >> 8
    gif.write_bytes(bytes(data))


def write_gif(frames, out, work, rate=GIF_FPS, colours=128, hold=HOLD):
    frames = trim_still_start(frames)
    x0, y0, x1, y1 = crop_box(frames)
    w, h = (x1 - x0) // 2 * 2, (y1 - y0) // 2 * 2
    listing = work / (out.stem + ".txt")
    listing.write_text("".join(f"file '{p}'\nduration {1 / FPS}\n" for p in frames))
    graph = (f"crop={w}:{h}:{x0}:{y0},fps={rate},split[a][b];"
             f"[a]palettegen=max_colors={colours}:stats_mode=diff[p];[b][p]paletteuse=dither=bayer:bayer_scale=4:diff_mode=rectangle")
    run(["ffmpeg", "-loglevel", "error", "-y", "-f", "concat", "-safe", "0", "-i", str(listing), "-vf", graph, "-loop", "0", str(out)])
    if hold:
        hold_last_frame(out, hold)


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--wails3", required=True, help="a wails3 built from this checkout")
    parser.add_argument("--out", default=str(ASSETS), help="where the GIFs go")
    parser.add_argument("pictures", nargs="*", help="which pictures; all by default")
    args = parser.parse_args()
    for tool in ("go", "ffmpeg"):
        if not shutil.which(tool):
            sys.exit(f"error: {tool} is not on your PATH")
    out = Path(args.out)
    chosen = args.pictures or list(PICTURES)
    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        app = make_project(args.wails3, work)
        for picture in chosen:
            video = record(app, picture, work)
            gif = out / f"{picture}.gif"
            write_gif(frames_of(video, work), gif, work, *LIGHTER.get(picture, (GIF_FPS, 128)), HOLDS.get(picture, HOLD))
            print(f"{gif.name}: {gif.stat().st_size // 1024} KB")


if __name__ == "__main__":
    main()
