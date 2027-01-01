#!/usr/bin/env python3
"""Generate native sRGB theme values from checked-in shadcn/tweakcn snapshots.

No network or CSS runtime is required. OKLCH converts through Oklab to linear
sRGB, then applies the sRGB transfer function. Out-of-gamut channels are clipped
for the existing 8-bit renderer; this is not browser perceptual gamut mapping.
"""
import json
import math
from pathlib import Path
import re
import subprocess

ROOT = Path(__file__).resolve().parent.parent
COLOR_TOKENS = (
    'background foreground card card-foreground popover popover-foreground '
    'primary primary-foreground secondary secondary-foreground muted muted-foreground '
    'accent accent-foreground destructive destructive-foreground border input ring '
    'sidebar sidebar-foreground sidebar-primary sidebar-primary-foreground '
    'sidebar-accent sidebar-accent-foreground sidebar-border sidebar-ring'
).split()


def color(value):
    match = re.fullmatch(r'oklch\(([-\d.]+) ([-\d.]+) ([-\d.]+)(?: / ([-\d.]+)%)?\)', value)
    if not match:
        raise ValueError(f'Unsupported upstream color: {value}')
    light, chroma, hue = map(float, match.groups()[:3])
    a = chroma * math.cos(math.radians(hue))
    b = chroma * math.sin(math.radians(hue))
    l = (light + .3963377774*a + .2158037573*b)**3
    m = (light - .1055613458*a - .0638541728*b)**3
    s = (light - .0894841775*a - 1.291485548*b)**3
    linear = [4.0767416621*l - 3.3077115913*m + .2309699292*s,
              -1.2684380046*l + 2.6097574011*m - .3413193965*s,
              -.0041960863*l - .7034186147*m + 1.707614701*s]
    channels = []
    for channel in linear:
        encoded = 12.92*channel if channel <= .0031308 else 1.055*channel**(1/2.4)-.055
        channels.append(math.floor(max(0, min(1, encoded))*255+.5))
    opacity = float(match[4])/100 if match[4] else 1
    if opacity != 1:
        return 'color.NRGBA{%s}' % ', '.join(map(str, channels+[math.floor(opacity*255+.5)]))
    return 'RGB(0x%02x%02x%02x)' % tuple(channels)


def luminance(value):
    """WCAG relative luminance of an opaque generated colour."""
    match = re.fullmatch(r'RGB\(0x([0-9a-f]{6})\)', color(value))
    if not match:
        raise ValueError(f'Focus ring and its surfaces must be opaque: {value}')
    channels = [int(match[1][i:i+2], 16)/255 for i in (0, 2, 4)]
    linear = [c/12.92 if c <= .04045 else ((c+.055)/1.055)**2.4 for c in channels]
    return .2126*linear[0] + .7152*linear[1] + .0722*linear[2]


def contrast(first, second):
    high, low = sorted([luminance(first), luminance(second)], reverse=True)
    return (high+.05) / (low+.05)


# A focus ring needs 3:1 against what it is drawn on (WCAG 2.2, 1.4.11). Upstream
# palettes often fall short, so a ring that does is moved in OKLCH lightness, hue
# and chroma kept, just far enough to pass.
FOCUS_CONTRAST = 3.03


def focus_ring(ring, surfaces):
    if min(contrast(ring, surface) for surface in surfaces) >= 3:
        return ring
    match = re.fullmatch(r'oklch\(([-\d.]+) ([-\d.]+) ([-\d.]+)\)', ring)
    if not match:
        raise ValueError(f'Unsupported focus ring: {ring}')
    light, chroma, hue = map(float, match.groups())
    darker = sum(luminance(surface) for surface in surfaces)/len(surfaces) > .18
    low, high = (0., light) if darker else (light, 1.)
    best = None
    for _ in range(40):
        middle = (low+high)/2
        candidate = f'oklch({middle:.4f} {chroma:g} {hue:g})'
        if min(contrast(candidate, surface) for surface in surfaces) >= FOCUS_CONTRAST:
            best = candidate
            low, high = (middle, high) if darker else (low, middle)
        else:
            low, high = (low, middle) if darker else (middle, high)
    if best is None:
        raise ValueError(f'No lightness gives {ring} 3:1 against {surfaces}')
    return best


def radius_pixels(value):
    match = re.fullmatch(r'(\d+(?:\.\d+)?|\.\d+)(rem|px)?', value)
    if not match or (match[2] is None and float(match[1]) != 0):
        raise ValueError(f'Unsupported upstream radius: {value}')
    radius = float(match[1]) * (16 if match[2] == 'rem' else 1)
    if not math.isfinite(radius) or radius > 16384:
        raise ValueError(f'Invalid upstream radius: {value}')
    return radius


def theme_lines(values, mode):
    # Only native Theme fields are emitted. Font, shadow, spacing and CSS rules
    # remain in the source snapshot for future support, never silently executed.
    values = values | {
        'ring': focus_ring(values['ring'], [values[k] for k in ('background', 'card', 'muted', 'popover')]),
        'sidebar-ring': focus_ring(values['sidebar-ring'], [values['sidebar']]),
    }
    lines = ['{']
    for key in COLOR_TOKENS:
        field = ''.join(word.title() for word in key.split('-'))
        lines.append(f'{field}: {color(values[key])},')
    lines.append('Chart: [5]color.NRGBA{'+','.join(color(values[f'chart-{i}']) for i in range(1, 6))+'},')
    lines.append(f'Radius: {radius_pixels(values["radius"]):g}, Dark: {str(mode=="dark").lower()},')
    return lines + ['},']


def generate(snapshot, tweakcn):
    entries = snapshot['themes']
    neutral = next(entry['cssVars'] for entry in entries if entry['name'] == 'neutral')
    all_entries = entries + tweakcn['themes']
    names = [entry['name'] for entry in all_entries]
    if len(set(names)) != len(names) or any(not re.fullmatch(r'[a-z][a-z0-9]*(?:-[a-z0-9]+)*', name) for name in names):
        raise ValueError('Preset names must be unique lowercase identifiers')
    constants = ['Theme'+''.join(word.title() for word in name.split('-')) for name in names]
    if len(set(constants)) != len(constants):
        raise ValueError('Preset names generate duplicate Go constants')
    lines = ['// Cynhyrchwyd y ffeil hon yn awtomatig. PEIDIWCH Â MODIWL',
             '// Code generated by scripts/generate-themes.py; DO NOT EDIT.',
             '// Sources: '+snapshot['source'], '// '+tweakcn['source'],
             '// Licenses: assets/shadcn-LICENSE.txt, assets/tweakcn-LICENSE.txt',
             '', 'package fluidui', 'import "image/color"',
             '// ThemePreset identifies a built-in shadcn or tweakcn palette.',
             'type ThemePreset string', 'const (']
    for entry, name in zip(all_entries, constants):
        lines.append(f'{name} ThemePreset = "{entry["name"]}"')
    lines += [')', '// ThemePresets returns the available palettes in stable display order.',
              'func ThemePresets() []ThemePreset { return []ThemePreset{'+','.join(constants)+'} }',
              '// Label returns the upstream display name, or the identifier for an unknown preset.',
              'func (p ThemePreset) Label() string { if label, ok := themePresetLabels[p]; ok { return label }; return string(p) }',
              'var themePresetLabels = map[ThemePreset]string{']
    for entry, name in zip(all_entries, constants):
        lines.append(name+': '+json.dumps(entry.get('label', entry['name'].title()))+',')
    lines += ['}', 'var themePresets = map[ThemePreset][2]Theme{']
    for i, (entry, name) in enumerate(zip(all_entries, constants)):
        lines.append(name+': {')
        for mode in ('light', 'dark'):
            if i < len(entries):
                values = neutral[mode] | entry['cssVars'][mode]
                values.setdefault('destructive-foreground', 'oklch(1 0 0)')
                values['radius'] = entry['cssVars']['light'].get('radius', '.625rem')
            else:
                values = entry['cssVars'].get('theme', {}) | entry['cssVars'][mode]
            lines += theme_lines(values, mode)
        lines.append('},')
    lines.append('}')
    return subprocess.check_output(['gofmt'], input='\n'.join(lines).encode())


if __name__ == '__main__':
    snapshot = json.loads((ROOT/'reference/upstream/theme-presets.json').read_text())
    tweakcn = json.loads((ROOT/'reference/upstream/tweakcn-presets.json').read_text())
    (ROOT.parent.parent/'pkg/fluidui/theme_presets.go').write_bytes(generate(snapshot, tweakcn))
