"""Build a local raster Skia/Fontations library matching the reference Chromium revision.

The Rust bridge uses Cargo instead of Skia's Bazel action. All generated sources,
tool binaries, dependencies and libraries are under ignored native/skia/.
"""
import hashlib
import json
import os
import pathlib
import platform
import shlex
import subprocess
import sys
import urllib.request

root = pathlib.Path(__file__).resolve().parent.parent
native = root / "native/skia"
source = native / "source"
revision = "14c2431eaed7c0a097d197caa3669cda996c63b7"
windows = sys.platform == "win32"
darwin = platform.system() == "Darwin"
exe = ".exe" if windows else ""


def run(args, cwd=source, env=None):
    print("Running:", " ".join(str(a) for a in args), flush=True)
    subprocess.run([str(a) for a in args], cwd=cwd, env=env, check=True)


def write_text(path, text):
    if not path.exists() or path.read_text(encoding="utf-8") != text:
        path.write_text(text, encoding="utf-8")


native.mkdir(parents=True, exist_ok=True)
if not (native / "sk_capi.h").exists():
    url = "https://github.com/richardwilkes/cskia/releases/download/v0.142.0/sk_capi.h"
    (native / "sk_capi.h").write_bytes(urllib.request.urlopen(url).read())
if hashlib.sha256((native / "sk_capi.h").read_bytes()).hexdigest() != 'bb5d1ed64085a5913369aba73b8b50e7934042b29acd8afa9ace33a52e729f7f':
    sys.exit("native/skia/sk_capi.h does not match the pinned bridge ABI")
if not (source / ".git").exists():
    source.mkdir(exist_ok=True)
    run(["git", "init", "--quiet"], source)
    run(["git", "fetch", "--depth", "1", "https://github.com/google/skia.git", revision])
    run(["git", "checkout", "--quiet", "--detach", "FETCH_HEAD"])
head = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=source, text=True).strip()
if head != revision:
    sys.exit("native/skia/source is at a different revision; refusing to replace it")
if not (source / ("bin/gn" + exe)).exists():
    run([sys.executable, "bin/fetch-gn"])
if not (source / ("third_party/ninja/ninja" + exe)).exists():
    run([sys.executable, "bin/fetch-ninja"])

crate = source / "src/ports/fontations"
write_text(crate / "Cargo.toml", '''[package]
name = "wails_skia_fontations"
version = "0.1.0"
edition = "2021"

[lib]
name = "bridge_rust_side"
path = "src/ffi.rs"
crate-type = ["staticlib"]

[dependencies]
cxx = "=1.0.168"
font-types = "=0.12.0"
read-fonts = "=0.40.1"
skrifa = "=0.43.2"

[build-dependencies]
cxx-build = "=1.0.168"
''')
write_text(crate / "build.rs", '''fn main() {
    cxx_build::bridge("src/ffi.rs")
        .include("../../..")
        .flag_if_supported("-std=c++20")
        .flag_if_supported("-fPIC")
        .compile("fontations_ffi");
    println!("cargo:rerun-if-changed=src");
}
''')
write_text(crate / "Cargo.lock", (root / "scripts/fontations-Cargo.lock").read_text())
target = native / "cargo"
cxx = os.environ.get("CXX", "clang++" if darwin else "g++")
cc = os.environ.get("CC", "clang" if darwin else "gcc")
ar = os.environ.get("AR", "ar")
if windows:
    sys.path.insert(0, str(root / "scripts"))
    from skia_windows import configure
    configure(source, sys.executable)
env = dict(os.environ, CARGO_TARGET_DIR=str(target), RUSTFLAGS="-C relocation-model=pic", CXX=cxx, CC=cc)
if darwin:
    # Cargo's C++ support and the final dylib must agree on the host target.
    # Cross-deployment needs matching Rust and package-manager dependencies.
    env.setdefault("MACOSX_DEPLOYMENT_TARGET", platform.mac_ver()[0])
args = ["cargo", "build", "--release", "--manifest-path", crate / "Cargo.toml"]
if (crate / "Cargo.lock").exists():
    args.append("--locked")
run(args, root, env)

headers = list((target / "release/build").glob("wails_skia_fontations-*/out/cxxbridge/include/wails_skia_fontations/src/ffi.rs.h"))
if len(headers) != 1:
    sys.exit(f"expected one generated Fontations header, found {len(headers)}")
generated = headers[0].parents[3]
cpp = generated / "sources/wails_skia_fontations/src/ffi.rs.cc"

# Preserve the GN graph and replace only its Rust build action. The Cargo static
# archive already includes CXX's native support library, so its GN companion
# archive is empty. The generated FFI source remains a normal Skia C++ input.
build = source / "BUILD.gn"
text = build.read_text().replace('script = "gn/bazel_build.py"', 'script = "gn/wails-fontations-cargo.py"')
write_text(build, text)
copy_script = f'''import pathlib, shutil
out = pathlib.Path.cwd()
shutil.copyfile({str(target / "release/libbridge_rust_side.a")!r}, out / "libbridge_rust_side.a")
dest = out / "src/ports/fontations/src"
dest.mkdir(parents=True, exist_ok=True)
shutil.copyfile({str(headers[0])!r}, dest / "ffi.rs.h")
shutil.copyfile({str(cpp)!r}, dest / "ffi.rs.cc")
(out / "libcxx_cc.a").write_bytes(b"!<arch>\\n")
include = out / "third_party/rust/cxx/v1"
include.mkdir(parents=True, exist_ok=True)
shutil.copyfile({str(generated / "include/rust/cxx.h")!r}, include / "cxx.h")
'''
write_text(source / "gn/wails-fontations-cargo.py", copy_script)

native_defines = ["-DSK_SUPPORT_UNSPANNED_APIS", "-DSK_R32_SHIFT=16"]
if windows:
    native_defines.append("-DNOMINMAX")
if darwin:
    # Chromium enables legacy shader contexts for byte-accurate layer restore.
    # Keep the established Linux library configuration unchanged.
    native_defines.append("-DSK_ENABLE_LEGACY_SHADERCONTEXT")

native_defines = ["-DSK_SUPPORT_UNSPANNED_APIS", "-DSK_R32_SHIFT=16"]
if darwin:
    # Chromium enables legacy shader contexts for byte-accurate layer restore.
    # Keep the established Linux library configuration unchanged.
    native_defines.append("-DSK_ENABLE_LEGACY_SHADERCONTEXT")

flags = {
    "cc": cc, "cxx": cxx, "is_debug": False, "is_official_build": True,
    "skia_use_partition_alloc": False, "skia_enable_tools": False, "skia_enable_pdf": False,
    "skia_enable_skottie": False, "skia_enable_svg": False,
    "skia_enable_ganesh": False, "skia_enable_graphite": False,
    "skia_use_gl": False, "skia_use_fontations": True,
    "skia_use_fontconfig": False, "skia_use_freetype": False,
    "skia_use_fonthost_mac": darwin,
    "skia_use_harfbuzz": False, "skia_use_icu": False,
    "skia_use_expat": False, "skia_use_perfetto": False,
    "skia_use_piex": False, "skia_use_wuffs": False,
    "skia_use_zlib": True, "skia_use_xps": False,
    "skia_use_libjpeg_turbo_decode": False, "skia_use_libjpeg_turbo_encode": False,
    "skia_use_libpng_decode": True, "skia_use_system_libpng": True, "skia_use_libpng_encode": False,
    "skia_use_libwebp_decode": False, "skia_use_libwebp_encode": False,
    "skia_use_rust_png_decode": False, "skia_use_rust_png_encode": False,
    "skia_use_dng_sdk": False, "skia_use_lua": False,
    # The reference surface is BGRA. Skia only preserves LCD text on its native
    # N32 format, which otherwise defaults to RGBA on macOS.
    "extra_cflags": ["-fPIC", *native_defines],
}
png_cflags, png_libs = [], ["-lpng", "-lz"]
if windows:
    # Runtime FLUIDUI_NATIVE_DIR accepts a semicolon-separated DLL search list;
    # building needs one prefix containing both include/ and lib/.
    dependencies = pathlib.Path(os.environ.get("FLUIDUI_NATIVE_PREFIX", root / "native/windows/ucrt64"))
    flags.update({"ar": ar, "skia_enable_fontmgr_win": True, "skia_enable_fontmgr_win_gdi": False,
                  "extra_cflags": [*native_defines, "-DWIN32_LEAN_AND_MEAN", "-Wa,-mbig-obj", "-DSKCMS_HAS_MUSTTAIL=0",
                                   "-I" + str(dependencies / "include").replace("\\", "/")]})
    png_libs = ["-L", dependencies / "lib", "-lpng16", "-lz"]
if darwin:
    png_cflags = shlex.split(subprocess.check_output(["pkg-config", "--cflags", "libpng"], text=True))
    png_libs = shlex.split(subprocess.check_output(["pkg-config", "--libs", "libpng"], text=True)) + ["-lz"]
    flags["extra_cflags"] += png_cflags
    # Skia's GN toolchain has its own Apple target; only the outer bridge and
    # Rust dependency need the host's deployment target.
    png_cflags += ["-mmacosx-version-min=" + env["MACOSX_DEPLOYMENT_TARGET"]]
out = source / ("out/wails-chromium-macos" if darwin else "out/wails")
run([source / ("bin/gn" + exe), "gen", out, "--args=" + " ".join(f"{k}={json.dumps(v)}" for k, v in flags.items())])
run([source / ("third_party/ninja/ninja" + exe), "-C", out, "-j", os.environ.get("SKIA_JOBS", "8"), "skia"])
dest = native / "chromium"
dest.mkdir(exist_ok=True)
name = "skia.dll" if windows else "libskia.so"
library = dest / (name + ".next")
if darwin:
    link = ["-dynamiclib", "-Wl,-install_name,@rpath/libskia.so",
            f"-Wl,-force_load,{out / 'libskia.a'}", out / "libbridge_rust_side.a",
            "-framework", "CoreFoundation", "-framework", "CoreGraphics",
            "-framework", "CoreText", "-framework", "ImageIO", "-framework", "Security"]
else:
    link = ["-shared", "-Wl,--whole-archive", out / "libskia.a", "-Wl,--no-whole-archive",
            "-Wl,--start-group", out / "libbridge_rust_side.a", "-Wl,--end-group"]
    if windows:
        link += ["-lws2_32", "-luserenv", "-lbcrypt", "-lntdll", "-ladvapi32", "-lole32", "-luuid"]
    else:
        link += ["-ldl", "-lpthread", "-lm"]
pic_flags = [] if windows else ["-fPIC"]
run([cxx, *pic_flags, "-std=c++20", *native_defines, "-I", source,
     *png_cflags, root / "scripts/fontations_bridge.cpp", *link, "-o", library, *png_libs], root)
library.replace(dest / name)
metadata = {"chromium": "151.0.7922.71", "skia": revision, "fontations": "skrifa 0.43.2",
            "font_backend": "DirectWrite" if windows else "Fontations/CoreText" if darwin else "Fontations",
            "raster": "cpu", "compiler": cxx}
if windows:
    metadata["profiles"] = ["chromium-windows"]
else:
    metadata["profiles"] = ["chromium-linux", "chromium-macos"] if darwin else ["chromium-linux"]
(dest / "build.json").write_text(json.dumps(metadata, indent=2) + "\n")
print("Built", dest / name)
