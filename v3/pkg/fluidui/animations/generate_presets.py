#!/usr/bin/env python3
"""Generate Go Animate.css presets from the upstream 4.1.1 stylesheet.

Usage: python3 generate_presets.py [animate.css] [output.go]

The stylesheet is vendored under testdata so generation is reproducible without
network access. Only @keyframes, .animate__* timing/origin, and transform/
opacity declarations are read.
"""
import math
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
SOURCE = Path(sys.argv[1]) if len(sys.argv) > 1 else ROOT / "testdata" / "animate-4.1.1.css"
OUTPUT = Path(sys.argv[2]) if len(sys.argv) > 2 else ROOT / "presets_generated.go"

CATEGORIES = {
    "bounce": "attention", "flash": "attention", "pulse": "attention",
    "rubberBand": "attention", "shakeX": "attention", "shakeY": "attention",
    "headShake": "attention", "swing": "attention", "tada": "attention",
    "wobble": "attention", "jello": "attention", "heartBeat": "attention",
    "backInDown": "back-in", "backInLeft": "back-in", "backInRight": "back-in",
    "backInUp": "back-in",
    "backOutDown": "back-out", "backOutLeft": "back-out", "backOutRight": "back-out",
    "backOutUp": "back-out",
    "bounceIn": "bounce-in", "bounceInDown": "bounce-in", "bounceInLeft": "bounce-in",
    "bounceInRight": "bounce-in", "bounceInUp": "bounce-in",
    "bounceOut": "bounce-out", "bounceOutDown": "bounce-out", "bounceOutLeft": "bounce-out",
    "bounceOutRight": "bounce-out", "bounceOutUp": "bounce-out",
    "flip": "flip", "flipInX": "flip", "flipInY": "flip",
    "flipOutX": "flip", "flipOutY": "flip",
    "lightSpeedInRight": "lightspeed", "lightSpeedInLeft": "lightspeed",
    "lightSpeedOutRight": "lightspeed", "lightSpeedOutLeft": "lightspeed",
    "rotateIn": "rotate-in", "rotateInDownLeft": "rotate-in",
    "rotateInDownRight": "rotate-in", "rotateInUpLeft": "rotate-in",
    "rotateInUpRight": "rotate-in",
    "rotateOut": "rotate-out", "rotateOutDownLeft": "rotate-out",
    "rotateOutDownRight": "rotate-out", "rotateOutUpLeft": "rotate-out",
    "rotateOutUpRight": "rotate-out",
    "hinge": "special", "jackInTheBox": "special", "rollIn": "special", "rollOut": "special",
    "zoomIn": "zoom-in", "zoomInDown": "zoom-in", "zoomInLeft": "zoom-in",
    "zoomInRight": "zoom-in", "zoomInUp": "zoom-in",
    "zoomOut": "zoom-out", "zoomOutDown": "zoom-out", "zoomOutLeft": "zoom-out",
    "zoomOutRight": "zoom-out", "zoomOutUp": "zoom-out",
    "slideInDown": "slide-in", "slideInLeft": "slide-in",
    "slideInRight": "slide-in", "slideInUp": "slide-in",
    "slideOutDown": "slide-out", "slideOutLeft": "slide-out",
    "slideOutRight": "slide-out", "slideOutUp": "slide-out",
}

def category(name):
    if name in CATEGORIES:
        return CATEGORIES[name]
    if name.startswith("fadeIn"):
        return "fade-in"
    if name.startswith("fadeOut"):
        return "fade-out"
    return "other"

def strip_comments(css):
    return re.sub(r"/\*.*?\*/", "", css, flags=re.S)

def parse_declarations(text):
    values = {}
    for item in text.split(";"):
        if ":" not in item:
            continue
        key, value = item.split(":", 1)
        key = key.strip().lower()
        if key.startswith("-webkit-"):
            key = key[len("-webkit-"):]
        value = value.strip()
        if value:
            values[key] = value
    return values

def parse_selector_list(selector):
    out = []
    for part in selector.split(","):
        part = part.strip().lower()
        if not part:
            continue
        if part == "from":
            out.append(0.0)
        elif part == "to":
            out.append(1.0)
        elif part.endswith("%"):
            try:
                out.append(float(part[:-1]) / 100)
            except ValueError:
                pass
    return out

def parse_timing(value):
    value = " ".join(value.split())
    cubic = re.fullmatch(r"cubic-bezier\(([^)]*)\)", value)
    if cubic:
        nums = [float(x) for x in cubic.group(1).split(",")]
        if len(nums) == 4:
            return "CubicBezier(%s)" % ", ".join(fnum(n) for n in nums)
    steps = re.fullmatch(r"steps\(([^)]*)\)", value)
    if steps:
        args = [x.strip() for x in steps.group(1).split(",")]
        if args:
            try:
                count = int(float(args[0]))
            except ValueError:
                return None
            pos = "StepJumpEnd"
            if len(args) > 1:
                p = args[1].lower()
                pos = {
                    "start": "StepJumpStart", "jump-start": "StepJumpStart",
                    "end": "StepJumpEnd", "jump-end": "StepJumpEnd",
                    "jump-none": "StepJumpNone", "none": "StepJumpNone",
                    "jump-both": "StepJumpBoth", "both": "StepJumpBoth",
                }.get(p, "StepJumpEnd")
            return "Steps(%d, %s)" % (count, pos)
    return {
        "linear": "Linear",
        "ease": "Ease",
        "ease-in": "EaseIn",
        "ease-out": "EaseOut",
        "ease-in-out": "EaseInOut",
        "step-start": "Steps(1, StepJumpStart)",
        "step-end": "Steps(1, StepJumpEnd)",
    }.get(value)

def parse_length(value):
    value = value.strip().lower()
    if value.endswith("%"):
        return float(value[:-1]), True
    if value.endswith("px"):
        return float(value[:-2]), False
    return float(value), False

def add_axis(props, axis, value):
    amount, percent = parse_length(value)
    if axis == "x":
        props["x_percent" if percent else "x"] = amount
    else:
        props["y_percent" if percent else "y"] = amount

def parse_transform(value):
    props = {}
    value = re.sub(r"\s+", " ", value.strip())
    functions = re.findall(r"([a-zA-Z0-9]+)\(([^)]*)\)", value)
    for name, args in functions:
        name = name.lower()
        parts = [p.strip() for p in args.split(",") if p.strip()]
        try:
            if name == "translate3d" and len(parts) >= 2:
                add_axis(props, "x", parts[0]); add_axis(props, "y", parts[1])
            elif name == "translate" and len(parts) >= 2:
                add_axis(props, "x", parts[0]); add_axis(props, "y", parts[1])
            elif name == "translatex" and parts:
                add_axis(props, "x", parts[0])
            elif name == "translatey" and parts:
                add_axis(props, "y", parts[0])
            elif name == "scale3d" and len(parts) >= 2:
                props["scale_x"] = float(parts[0]); props["scale_y"] = float(parts[1])
            elif name == "scale" and parts:
                props["scale_x"] = float(parts[0]); props["scale_y"] = float(parts[0])
            elif name == "scalex" and parts:
                props["scale_x"] = float(parts[0])
            elif name == "scaley" and parts:
                props["scale_y"] = float(parts[0])
            elif name in ("rotate", "rotatez") and parts:
                props["rotate"] = float(parts[0].replace("deg", ""))
            elif name == "rotate3d" and len(parts) >= 4:
                x, y, z = float(parts[0]), float(parts[1]), float(parts[2])
                angle = float(parts[3].replace("deg", ""))
                if abs(z) >= max(abs(x), abs(y)):
                    props["rotate"] = angle
                elif abs(x) > abs(y):
                    props["scale_y"] = math.cos(math.radians(angle))
                else:
                    props["scale_x"] = math.cos(math.radians(angle))
            elif name == "skewx" and parts:
                props["skew_x"] = float(parts[0].replace("deg", ""))
            elif name == "skewy" and parts:
                props["skew_y"] = float(parts[0].replace("deg", ""))
            elif name == "skew" and parts:
                props["skew_x"] = float(parts[0].replace("deg", ""))
                if len(parts) > 1:
                    props["skew_y"] = float(parts[1].replace("deg", ""))
            # perspective, translateZ, matrix and other 3D-only functions are
            # intentionally ignored; the 2D projection is carried above.
        except ValueError:
            continue
    return props

def parse_origin(value):
    parts = value.lower().split()
    x, y = 0.5, 0.5
    has_x, has_y = False, False
    for part in parts:
        if part in ("left", "right"):
            x, has_x = (0.0 if part == "left" else 1.0), True
        elif part in ("top", "bottom"):
            y, has_y = (0.0 if part == "top" else 1.0), True
        elif part == "center":
            # Center contributes only to the axis it is the sole value for;
            # "top center" leaves the vertical top in place.
            x, has_x = 0.5, True
        elif part.endswith("%"):
            try:
                value = float(part[:-1]) / 100
                if not has_x:
                    x, has_x = value, True
                else:
                    y, has_y = value, True
            except ValueError:
                pass
    if not has_y and len(parts) == 1 and parts[0] == "center":
        y = 0.5
    return x, y

def fnum(value):
    if value == 0:
        return "0"
    if value == int(value):
        return str(int(value))
    return ("%.6f" % value).rstrip("0").rstrip(".")

def parse(css):
    css = strip_comments(css)
    classes = {}
    for match in re.finditer(r"\.animate__([A-Za-z0-9_-]+)\s*\{([^}]*)\}", css):
        name, body = match.group(1), match.group(2)
        if name == "animated" or name.startswith("delay") or name in ("faster", "fast", "slow", "slower"):
            continue
        decl = parse_declarations(body)
        classes.setdefault(name, {})
        for duration in re.findall(r"animation-duration:\s*([^;]+);", body):
            duration = duration.strip()
            m = re.search(r"calc\(1s\s*\*\s*([0-9.]+)\)", duration) or re.search(r"^([0-9.]+)s$", duration)
            if m:
                classes[name]["duration"] = float(m.group(1))
                break
        if "animation-timing-function" in decl:
            classes[name]["timing"] = parse_timing(decl["animation-timing-function"])
        if "transform-origin" in decl:
            classes[name]["origin"] = parse_origin(decl["transform-origin"])
    frames_by_name = {}
    order = []
    for match in re.finditer(r"@keyframes\s+([A-Za-z0-9_-]+)\s*\{", css):
        name = match.group(1)
        start = match.end()
        depth = 1
        i = start
        while i < len(css) and depth:
            if css[i] == "{": depth += 1
            elif css[i] == "}": depth -= 1
            i += 1
        body = css[start:i-1]
        rules = []
        for rule in re.finditer(r"([^{}]+)\{([^{}]*)\}", body):
            times = parse_selector_list(rule.group(1))
            if not times:
                continue
            decl = parse_declarations(rule.group(2))
            transforms = parse_transform(decl.get("transform", "")) if "transform" in decl else {}
            opacity = None
            if "opacity" in decl:
                try: opacity = float(decl["opacity"])
                except ValueError: pass
            easing = parse_timing(decl["animation-timing-function"]) if "animation-timing-function" in decl else None
            for t in times:
                rules.append((t, transforms, opacity, easing))
        if rules:
            rules.sort(key=lambda rule: rule[0])
            # CSS uses the underlying value at an omitted 0%/100% endpoint.
            # FluidUI widgets start from identity, so materialize those
            # endpoints explicitly instead of holding the nearest keyframe.
            if rules[0][0] > 0:
                rules.insert(0, (0.0, {}, None, None))
            if rules[-1][0] < 1:
                rules.append((1.0, {}, None, None))
            frames_by_name[name] = rules
            order.append(name)
    presets = []
    for name in order:
        rules = frames_by_name[name]
        used = set()
        for _, transforms, opacity, _ in rules:
            used.update(transforms)
            if opacity is not None: used.add("opacity")
        cls = classes.get(name, {})
        ox, oy = cls.get("origin", (0.5, 0.5))
        duration = cls.get("duration", 1.0)
        default_easing = cls.get("timing", "Ease")
        frames = []
        for t, transforms, opacity, easing in rules:
            props = transforms.copy()
            # Explicit defaults for every property the preset uses, so a
            # missing declaration cannot inherit a previous stop.
            if "x" in used or "x_percent" in used:
                props.setdefault("x", 0); props.setdefault("x_percent", 0)
            if "y" in used or "y_percent" in used:
                props.setdefault("y", 0); props.setdefault("y_percent", 0)
            if "scale_x" in used: props.setdefault("scale_x", 1)
            if "scale_y" in used: props.setdefault("scale_y", 1)
            if "rotate" in used: props.setdefault("rotate", 0)
            if "skew_x" in used: props.setdefault("skew_x", 0)
            if "skew_y" in used: props.setdefault("skew_y", 0)
            if "opacity" in used: props["opacity"] = 1 if opacity is None else opacity
            frames.append((t, props, easing, ox, oy))
        presets.append((name, category(name), duration, default_easing, frames))
    return presets

def chain(props, ox, oy, prefix="NewProps()"):
    out = prefix
    for key in ("x", "x_percent", "y", "y_percent", "scale_x", "scale_y", "rotate", "skew_x", "skew_y"):
        if key in props:
            method = {
                "x": "WithX", "x_percent": "WithXPercent",
                "y": "WithY", "y_percent": "WithYPercent",
                "scale_x": "WithScaleX", "scale_y": "WithScaleY",
                "rotate": "WithRotate", "skew_x": "WithSkewX", "skew_y": "WithSkewY",
            }[key]
            out += ".%s(%s)" % (method, fnum(props[key]))
    if "opacity" in props:
        out += ".WithOpacity(%s)" % fnum(props["opacity"])
    out += ".WithOrigin(%s, %s)" % (fnum(ox), fnum(oy))
    return out

def generate(presets):
    lines = []
    lines.append("// Cynhyrchwyd y ffeil hon yn awtomatig. PEIDIWCH Â MODIWL")
    lines.append("// Code generated by generate_presets.py from Animate.css 4.1.1; DO NOT EDIT.")
    lines.append("// Animate.css is Copyright 2021 Daniel Eden and licensed under the")
    lines.append("// Hippocratic License 2.1; see testdata/ANIMATE_CSS_LICENSE.")
    lines.append("")
    lines.append("package animations")
    lines.append("")
    lines.append("var presets = []Preset{")
    for name, cat, duration, ease, frames in presets:
        lines.append("\t{")
        lines.append('\t\tName: %s, Category: %s, Duration: %s, Easing: %s,' % (
            gostr(name), gostr(cat), fnum(duration), ease))
        lines.append("\t\tKeyframes: []Keyframe{")
        for t, props, easing, ox, oy in frames:
            expr = chain(props, ox, oy)
            ease_part = ""
            if easing:
                ease_part = ", Easing: " + easing
            lines.append("\t\t\t{At: %s, Props: %s%s}," % (fnum(t), expr, ease_part))
        lines.append("\t\t},")
        lines.append("\t},")
    lines.append("}")
    lines.append("")
    return "\n".join(lines)

def gostr(value):
    return '"' + value.replace("\\", "\\\\").replace('"', '\\"') + '"'

if __name__ == "__main__":
    css = SOURCE.read_text()
    presets = parse(css)
    OUTPUT.write_text(generate(presets))
    print("wrote %d presets to %s" % (len(presets), OUTPUT))
