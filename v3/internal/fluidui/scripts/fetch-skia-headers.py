"""Fetch the header dependencies matching the pinned cskia chrome/m142 archive."""
import concurrent.futures
import pathlib
import re
import urllib.request

root = pathlib.Path(__file__).resolve().parent.parent / "native/skia/headers"
pending = {"include/core/SkTypeface.h", "include/core/SkFontArguments.h", "include/core/SkPaint.h", "include/core/SkFont.h", "include/core/SkSurfaceProps.h", "include/core/SkShader.h", "include/core/SkCanvas.h", "include/core/SkRRect.h", "include/core/SkColorSpace.h", "include/core/SkImage.h", "include/core/SkPixmap.h", "include/core/SkSamplingOptions.h", "modules/skcms/skcms.h"}
done = set()


def fetch(name):
    target = root / name
    if not target.exists():
        data = urllib.request.urlopen("https://raw.githubusercontent.com/google/skia/chrome/m142/" + name).read()
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_bytes(data)
    return name, target.read_text()


while pending:
    batch = sorted(pending - done)
    pending = set()
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        for name, source in pool.map(fetch, batch):
            done.add(name)
            for path in re.findall(r'#include\s+"([^\"]+)"', source):
                if name.startswith("modules/skcms/") and path.startswith("src/"):
                    path = "modules/skcms/" + path
                if path.startswith(("include/", "modules/skcms/")) and path not in done:
                    pending.add(path)
print(f"Skia headers available: {len(done)}")
