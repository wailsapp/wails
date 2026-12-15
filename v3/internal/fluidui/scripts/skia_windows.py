"""Adapt the pinned Skia GN build to the Windows GNU toolchain.

Skia's Windows sources work with MinGW, but its GN configuration assumes MSVC.
Keep the Windows platform selection and source files while using its existing
GCC toolchain. Only the ignored, revision-checked native source tree is changed.
"""
import subprocess
import re


def configure(source, python):
    def write(name, text):
        path = source / name
        if not path.exists() or path.read_text(encoding="utf-8") != text:
            path.write_text(text, encoding="utf-8")

    def original(name):
        return subprocess.check_output(["git", "show", "HEAD:" + name], cwd=source).decode()

    text = original("gn/BUILDCONFIG.gn")
    text = text.replace('if (target_os == "win") {', 'if (false) {')
    text = text.replace('if (is_win) {\n  # Windows tool chain', 'if (false) {\n  # Windows tool chain')
    write("gn/BUILDCONFIG.gn", text)

    # Every Windows-specific condition in this file selects MSVC flags or SDK
    # paths, rather than a platform source. GNU uses its own CRT and headers.
    text = original("gn/skia/BUILD.gn").replace("is_win", "false")
    write("gn/skia/BUILD.gn", text)
    text = original("modules/skcms/BUILD.gn").replace("is_win", "false")
    write("modules/skcms/BUILD.gn", text)

    # GCC 16 recognizes clang::musttail, but the Windows x64 ABI passes SIMD
    # arguments by copying, so these calls cannot meet its guarantee. Skia's
    # existing stack-checkpoint path handles long pipelines without musttail.
    text = original("src/core/SkRasterPipeline.h").replace(
        "#if __has_cpp_attribute(clang::musttail)",
        "#if !defined(__MINGW32__) && __has_cpp_attribute(clang::musttail)")
    write("src/core/SkRasterPipeline.h", text)

    # __forceinline is an MSVC keyword. MinGW's Windows headers sometimes
    # provide it as a macro, but public Skia headers must also compile alone.
    text = original("include/private/SkAttributes.h").replace(
        "if defined(SK_BUILD_FOR_WIN)", "if defined(SK_BUILD_FOR_WIN) && !defined(__MINGW32__)")
    write("include/private/SkAttributes.h", text)

    # MinGW publishes the raw COM ABI, without the Windows SDK's C++
    # convenience overloads for DirectWrite color glyphs.
    text = original("src/ports/SkScalerContext_win_dw.cpp")
    text = re.sub(r'(MoveTo(?:FirstChild|NextSibling)\(&\w+)(\))',
                  r'\1, sizeof(DWRITE_PAINT_ELEMENT)\2', text)
    text = text.replace('SetCurrentGlyph(glyphIndex, &paintElement, &clipBox, &attributes)',
                        'SetCurrentGlyph(glyphIndex, &paintElement, sizeof(paintElement), &clipBox, &attributes)')
    text = text.replace('paintReader->SetTextColor(dw_color_from(SkColor4f::FromColor(fRec.fForegroundColor)));',
                        'auto textColor = dw_color_from(SkColor4f::FromColor(fRec.fForegroundColor));\n    paintReader->SetTextColor(&textColor);')
    text = text.replace('GetGlyphImageFormats(glyph.getGlyphID(),', 'GetGlyphImageFormats_(glyph.getGlyphID(),')
    write("src/ports/SkScalerContext_win_dw.cpp", text)

    # Chromium keeps LCD font edging when a compositor layer cannot use LCD
    # text; unknown surface pixel geometry makes Skia derive an A8 mask from
    # the LCD mask. Our renderer requests grayscale explicitly on these layers,
    # so preserve the same mask generation instead of DirectWrite's separate
    # grayscale rasterizer (which has visibly different glyph coverage).
    text = original("src/ports/SkTypeface_win_dw.cpp").replace(
        "    rec->useStrokeForFakeBold();",
        "    rec->useStrokeForFakeBold();\n"
        "    if (rec->fMaskFormat == SkMask::kA8_Format) {\n"
        "        rec->fFlags |= SkScalerContext::kGenA8FromLCD_Flag;\n"
        "    }")
    write("src/ports/SkTypeface_win_dw.cpp", text)

    text = (source / "BUILD.gn").read_text()
    text = text.replace('if (is_win) {\n    cflags = [ "/arch:AVX2" ]',
                        'if (false) {\n    cflags = [ "/arch:AVX2" ]')
    text = text.replace('if (is_win) {\n    cflags = [ "/arch:AVX512" ]',
                        'if (false) {\n    cflags = [ "/arch:AVX512" ]')
    write("BUILD.gn", text)

    python = python.replace("\\", "/")
    text = original(".gn").replace('script_executable = "python3"',
                                   f'script_executable = "{python}"')
    write(".gn", text)
    text = original("gn/toolchain/BUILD.gn").replace('python3 ', f'\\"{python}\\" ')
    # GNU compiler and linker paths can contain spaces on Windows.
    prefix, marker, gcc = text.partition('template("gcc_like_toolchain")')
    for tool in ("cc", "cxx", "link"):
        gcc = gcc.replace(f"${tool} ", f'\\"${tool}\\" ')
    text = prefix + marker + gcc
    text = text.replace('rm_py = rebase_path("../rm.py")',
                        'rm_py = rebase_path("../wails-archive.py")')
    text = text.replace(
        f'$shell \\"{python}\\" \\"$rm_py\\" \\"{{{{output}}}}\\" && $ar rcs {{{{output}}}} @$rspfile',
        f'\\"{python}\\" \\"$rm_py\\" \\"$ar\\" \\"{{{{output}}}}\\" \\"@$rspfile\\"')
    write("gn/toolchain/BUILD.gn", text)
    write("gn/wails-archive.py", '''import pathlib, subprocess, sys
ar, output, response = sys.argv[1:]
archive = pathlib.Path(output).resolve()
if archive.parent != pathlib.Path.cwd().resolve():
    sys.exit("archive output must be inside the current GN output directory")
archive.unlink(missing_ok=True)
subprocess.run([ar, "rcs", str(archive), response], check=True)
''')
