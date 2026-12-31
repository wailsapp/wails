#!/usr/bin/env python3
"""Generate a read-only-source Go overlay for completed Metal buffer timestamps.

Does not build, run, fetch, or modify the supplied repository/Ebitengine checkout.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

HERE = Path(__file__).resolve().parent
DRIVER = Path("gpu/internal/graphicsdriver/metal/graphics_darwin.go")
MTL = Path("gpu/internal/graphicsdriver/metal/mtl/mtl_darwin.go")


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise ValueError(f"source anchor is missing or ambiguous: {before!r}")
    return text.replace(before, after, 1)


def patch_driver(text):
    text = replace_once(text, '\t"cmp"\n', '\t"cmp"\n\t"encoding/json"\n\t"os"\n\t"time"\n')
    text = replace_once(text, 'type Graphics struct {\n', 'type Graphics struct {\n\tfluidUITiming *fluidUITimingProbe\n')
    text = replace_once(text, '\t\tcolorSpace: colorSpace,\n', '\t\tcolorSpace: colorSpace,\n\t\tfluidUITiming: newFluidUITimingProbe(),\n')
    text = replace_once(text, '\t\tfor _, cb := range cbs {\n\t\t\tcb.Release()\n', '\t\tif g.fluidUITiming != nil {\n\t\t\tg.fluidUITiming.collect(frame, cbs)\n\t\t}\n\t\tfor _, cb := range cbs {\n\t\t\tcb.Release()\n')
    text = replace_once(text, '\tconst maxUnusedBuffers = 10\n', '\tg.finishFluidUITimingIfReady()\n\n\tconst maxUnusedBuffers = 10\n')
    return text + '\n' + (HERE / 'collector.go.txt').read_text()


def sha(data):
    return hashlib.sha256(data).hexdigest()


def prepare(repo, output):
    repo, output = repo.resolve(), output.resolve()
    if output == repo or repo in output.parents:
        raise ValueError("output must be outside the supplied repository")
    # Validate every anchor before writing any output. The source is opened read-only.
    originals = {DRIVER: (repo / DRIVER).read_bytes(), MTL: (repo / MTL).read_bytes()}
    if b'FluidUITiming' in originals[DRIVER] or b'FluidUITiming' in originals[MTL]:
        raise ValueError("source already contains a FluidUI timing probe")
    if 'func (cb CommandBuffer) Status() CommandBufferStatus' not in originals[MTL].decode():
        raise ValueError("unrecognized Metal command-buffer wrapper")
    patched = {
        DRIVER: patch_driver(originals[DRIVER].decode()),
        MTL: originals[MTL].decode() + '\n' + (HERE / 'timestamps.go.txt').read_text(),
    }
    output.mkdir(parents=True, exist_ok=False)
    mapping, files = {}, []
    for relative, text in patched.items():
        destination = output / relative.name
        destination.write_text(text)
        subprocess.run(['gofmt', '-w', str(destination)], check=True)
        mapping[str(repo / relative)] = str(destination)
        files.append({'source': str(repo / relative), 'overlay': str(destination),
                      'original_sha256': sha(originals[relative]),
                      'overlay_sha256': sha(destination.read_bytes())})
    (output / 'overlay.json').write_text(json.dumps({'Replace': mapping}, indent=2) + '\n')
    manifest = {'schema': 'fluidui-metal-probe-overlay-v1', 'repo': str(repo), 'files': files,
                'probe_templates_sha256': {name: sha((HERE / name).read_bytes()) for name in
                    ('prepare_overlay.py', 'collector.go.txt', 'timestamps.go.txt')}}
    (output / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    for relative, data in originals.items():
        if (repo / relative).read_bytes() != data:
            raise RuntimeError(f"source changed during preparation: {relative}")
    print(output / 'overlay.json')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--repo', type=Path, required=True, help='prepared fluidui source root')
    parser.add_argument('--out', type=Path, required=True, help='new scratch output directory outside repo')
    args = parser.parse_args()
    prepare(args.repo, args.out)
